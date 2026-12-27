package provider

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

var (
	ErrBankWebhookAuthentication = errors.New("invalid bank webhook signature or timestamp")
	ErrBankWebhookPayload        = errors.New("invalid bank webhook payload")
	bankSiteIDPattern            = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
	bankTransactionIDPattern     = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,128}$`)
)

type BankWebhook struct {
	siteID    string
	Prefix    string
	publicKey ed25519.PublicKey
}

type BankTransfer struct {
	ID         string `json:"id"`
	Direction  string `json:"direction"`
	Amount     int64  `json:"amount"`
	OccurredAt int64  `json:"occurredAt"`
	Code       string `json:"code"`
	BalanceOK  bool   `json:"balanceOk"`
}

func BankWebhookFromEnv() (*BankWebhook, error) {
	return newBankWebhook(os.Getenv("BANK_WEBHOOK_SITE_ID"), os.Getenv("BANK_WEBHOOK_ORDER_PREFIX"), os.Getenv("BANK_WEBHOOK_PUBLIC_KEY"))
}

func newBankWebhook(siteID, prefix, key string) (*BankWebhook, error) {
	if !bankSiteIDPattern.MatchString(siteID) || !vietQRPrefixPattern.MatchString(prefix) {
		return nil, fmt.Errorf("set BANK_WEBHOOK_SITE_ID and the two-letter BANK_WEBHOOK_ORDER_PREFIX")
	}
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
	if err != nil {
		return nil, fmt.Errorf("BANK_WEBHOOK_PUBLIC_KEY must be base64-encoded Ed25519 SPKI")
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	publicKey, ok := parsed.(ed25519.PublicKey)
	if err != nil || !ok {
		return nil, fmt.Errorf("BANK_WEBHOOK_PUBLIC_KEY must be base64-encoded Ed25519 SPKI")
	}
	return &BankWebhook{siteID: siteID, Prefix: prefix, publicKey: publicKey}, nil
}

func (w *BankWebhook) Verify(timestamp, signature string, rawBody []byte, now time.Time) (*BankTransfer, error) {
	ts, tsErr := strconv.ParseInt(timestamp, 10, 64)
	sig, sigErr := base64.StdEncoding.DecodeString(signature)
	if tsErr != nil || time.Unix(ts, 0).Before(now.Add(-300*time.Second)) || time.Unix(ts, 0).After(now.Add(300*time.Second)) || sigErr != nil {
		return nil, ErrBankWebhookAuthentication
	}
	signed := append([]byte(timestamp+"."+w.siteID+"."), rawBody...)
	if !ed25519.Verify(w.publicKey, signed, sig) {
		return nil, ErrBankWebhookAuthentication
	}
	var transfer BankTransfer
	if err := json.Unmarshal(rawBody, &transfer); err != nil ||
		!bankTransactionIDPattern.MatchString(transfer.ID) ||
		(transfer.Direction != "in" && transfer.Direction != "out") ||
		transfer.Amount <= 0 || transfer.Amount > payment.MaxVietQRAmount || transfer.OccurredAt <= 0 ||
		len(transfer.Code) > 32 || strings.ContainsRune(transfer.Code, 0) {
		return nil, ErrBankWebhookPayload
	}
	return &transfer, nil
}
