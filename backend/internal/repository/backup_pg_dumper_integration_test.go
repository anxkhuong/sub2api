//go:build integration

package repository

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type restoreTestStore struct {
	service.BackupObjectStore
	objects map[string][]byte
}

func (s restoreTestStore) UploadFile(_ context.Context, key, path, _ string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	s.objects[key] = data
	return int64(len(data)), nil
}

func (s restoreTestStore) Download(_ context.Context, key string) (io.ReadCloser, error) {
	data, ok := s.objects[key]
	if !ok {
		return nil, os.ErrNotExist
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s restoreTestStore) Delete(_ context.Context, key string) error {
	delete(s.objects, key)
	return nil
}

func newRestoreTestDatabase(t *testing.T, ctx context.Context) (*sql.DB, *config.Config) {
	t.Helper()
	name := "restore_test_" + uuid.NewString()[:8]
	quotedName := pq.QuoteIdentifier(name)
	_, err := integrationDB.ExecContext(ctx, "CREATE DATABASE "+quotedName)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DROP DATABASE " + quotedName + " WITH (FORCE)")
		require.NoError(t, err)
	})
	dsn, err := url.Parse(integrationDSN)
	require.NoError(t, err)
	dsn.Path = "/" + name
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, db.PingContext(ctx))
	port, err := strconv.Atoi(dsn.Port())
	require.NoError(t, err)
	password, _ := dsn.User.Password()
	cfg := &config.Config{Database: config.DatabaseConfig{
		Host: dsn.Hostname(), Port: port, User: dsn.User.Username(), Password: password,
		DBName: name, SSLMode: dsn.Query().Get("sslmode"),
	}}
	return db, cfg
}

func restoreTestGzip(t *testing.T, sqlText string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	_, err := io.WriteString(writer, sqlText)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func TestPgDumperRestoreFinancialData(t *testing.T) {
	for _, executable := range []string{"pg_dump", "psql"} {
		if _, err := exec.LookPath(executable); err != nil {
			t.Skipf("PostgreSQL client %s is required: %v", executable, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	sourceDB, cfg := newRestoreTestDatabase(t, ctx)
	require.NoError(t, ApplyMigrations(ctx, sourceDB))
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sourceDB)))
	fixture := newBatchBillingFixture(t, client, 100)
	suffix := uuid.NewString()
	order, err := client.PaymentOrder.Create().
		SetUserID(fixture.userID).SetUserEmail("restore@example.test").SetUserName("restore").
		SetAmount(100).SetPayAmount(12.469).SetRechargeCode(suffix).SetOutTradeNo(suffix).
		SetPaymentType(payment.TypeStripe).SetPaymentTradeNo("provider-restore-fixture").
		SetStatus(payment.OrderStatusCompleted).SetProviderSnapshot(map[string]any{"currency": "KWD"}).
		SetExpiresAt(time.Now().Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("example.test").Save(ctx)
	require.NoError(t, err)
	repo := &usageBillingRepository{db: sourceDB}
	receipt := service.PrepaidUsageReservation{
		Key:    service.PrepaidUsageKey{APIKeyID: fixture.keyA, RequestID: "prepaid:restore-settled", PayloadHash: "settled"},
		UserID: fixture.userID, AccountID: fixture.accountP, Model: "test-model", Amount: 7,
	}
	require.NoError(t, repo.ReservePrepaidUsage(ctx, receipt))
	require.NoError(t, repo.StagePrepaidUsage(ctx, receipt.Key, prepaidTestCharge(receipt, 2.5)))
	_, err = repo.SettlePrepaidUsage(ctx, receipt.Key)
	require.NoError(t, err)
	pending := receipt
	pending.Key.RequestID, pending.Key.PayloadHash, pending.Amount = "prepaid:restore-held", "held", 3
	require.NoError(t, repo.ReservePrepaidUsage(ctx, pending))

	financialState := func(t *testing.T, db *sql.DB) [9]string {
		t.Helper()
		var state [9]string
		err := db.QueryRowContext(ctx, `
			SELECT u.balance::text, u.frozen_balance::text, o.pay_amount::text, o.status,
				o.provider_snapshot->>'currency', o.payment_trade_no, s.balance_cost::text,
				p.held_amount::text, p.state
			FROM users u JOIN payment_orders o ON o.user_id = u.id
			JOIN usage_billing_settlements s ON s.user_id = u.id
			JOIN prepaid_usage_requests p ON p.user_id = u.id AND p.api_key_id = s.api_key_id
			WHERE o.id = $1 AND s.request_id = $2 AND p.request_id = $3
		`, order.ID, receipt.Key.RequestID, pending.Key.RequestID).Scan(&state[0], &state[1], &state[2],
			&state[3], &state[4], &state[5], &state[6], &state[7], &state[8])
		require.NoError(t, err)
		return state
	}
	want := financialState(t, sourceDB)
	require.Equal(t, [9]string{"94.50000000", "3.00000000", "12.469", payment.OrderStatusCompleted,
		"KWD", "provider-restore-fixture", "2.50000000", "3.00000000", "held"}, want)

	cfg.Totp.EncryptionKeyConfigured = true
	cfg.Totp.EncryptionKey = strings.Repeat("a", 64)
	encryptor, err := NewAESEncryptor(cfg)
	require.NoError(t, err)
	settings := NewSettingRepository(client)
	store := restoreTestStore{objects: make(map[string][]byte)}
	dumper := NewPgDumper(cfg, sourceDB)
	backup := service.NewBackupService(settings, cfg, encryptor,
		func(context.Context, *service.BackupS3Config) (service.BackupObjectStore, error) { return store, nil }, dumper)
	t.Cleanup(backup.Stop)
	_, err = backup.UpdateS3Config(ctx, service.BackupS3Config{Bucket: "restore-test", AccessKeyID: "fixture", SecretAccessKey: "fixture"})
	require.NoError(t, err)
	record, err := backup.CreateBackup(ctx, "manual", 0)
	require.NoError(t, err)
	require.Equal(t, "completed", record.Status)
	require.NotEmpty(t, store.objects[record.S3Key])

	cleanDB, cleanCfg := newRestoreTestDatabase(t, ctx)
	archive, err := gzip.NewReader(bytes.NewReader(store.objects[record.S3Key]))
	require.NoError(t, err)
	require.NoError(t, NewPgDumper(cleanCfg, cleanDB).Restore(ctx, archive))
	require.NoError(t, archive.Close())
	require.Equal(t, want, financialState(t, cleanDB))
	t.Log("full dump restored to an empty database with identical financial data")

	restoreStatus := func(t *testing.T, id, expected string) *service.BackupRecord {
		t.Helper()
		started, err := backup.StartRestore(ctx, id)
		require.NoError(t, err)
		require.Equal(t, "running", started.RestoreStatus)
		var final *service.BackupRecord
		require.EventuallyWithT(t, func(c *assert.CollectT) {
			var err error
			final, err = backup.GetBackupRecord(ctx, id)
			if assert.NoError(c, err) {
				assert.NotEqual(c, "running", final.RestoreStatus)
			}
		}, 90*time.Second, 250*time.Millisecond)
		require.Equal(t, expected, final.RestoreStatus, final.RestoreError)
		return final
	}
	_, err = sourceDB.ExecContext(ctx, "UPDATE users SET balance = 1 WHERE id = $1", fixture.userID)
	require.NoError(t, err)
	require.NotEmpty(t, restoreStatus(t, record.ID, "completed").RestoredAt)
	require.Equal(t, want, financialState(t, sourceDB))
	t.Log("full restore reported completed and recovered the financial snapshot")

	for _, multipart := range []bool{false, true} {
		name := "single object"
		if multipart {
			name = "split archive"
		}
		t.Run("SQL error in "+name, func(t *testing.T) {
			bad, err := backup.CreateBackup(ctx, "manual", 0)
			require.NoError(t, err)
			badSQL := restoreTestGzip(t, `
				UPDATE users SET balance = 0, frozen_balance = 0;
				UPDATE payment_orders SET pay_amount = 1;
				DELETE FROM usage_billing_settlements;
				SELECT 1/0;
			`)
			if multipart {
				parts := [][]byte{badSQL[:len(badSQL)/2], badSQL[len(badSQL)/2:]}
				for i, part := range parts {
					key := bad.S3Key + strconv.Itoa(i)
					store.objects[key] = part
					bad.Parts = append(bad.Parts, service.BackupPart{Index: i + 1, S3Key: key, SizeBytes: int64(len(part))})
				}
				rows, err := backup.ListBackups(ctx)
				require.NoError(t, err)
				for i := range rows {
					if rows[i].ID == bad.ID {
						rows[i] = *bad
					}
				}
				encoded, err := json.Marshal(rows)
				require.NoError(t, err)
				require.NoError(t, settings.Set(ctx, "backup_records", string(encoded)))
			} else {
				store.objects[bad.S3Key] = badSQL
			}
			failed := restoreStatus(t, bad.ID, "failed")
			require.Contains(t, failed.RestoreError, "division by zero")
			require.Empty(t, failed.RestoredAt)
			require.Equal(t, want, financialState(t, sourceDB))
		})
	}

	t.Run("truncated gzip input", func(t *testing.T) {
		bad, err := backup.CreateBackup(ctx, "manual", 0)
		require.NoError(t, err)
		truncated := restoreTestGzip(t, "UPDATE users SET balance = 0;\n")
		store.objects[bad.S3Key] = truncated[:len(truncated)-8]
		failed := restoreStatus(t, bad.ID, "failed")
		require.Contains(t, failed.RestoreError, "unexpected EOF")
		require.Empty(t, failed.RestoredAt)
		require.Equal(t, want, financialState(t, sourceDB))
	})
}
