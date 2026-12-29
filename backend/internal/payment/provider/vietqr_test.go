package provider

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestVietQREncodesOrderAmountAndBeneficiary(t *testing.T) {
	p := VietQR{bankBIN: "970454", accountNumber: "00123456789"}
	qr, err := p.CreatePayment(context.Background(), payment.CreatePaymentRequest{OrderID: "SB4KM7QX", Amount: "50000"})
	require.NoError(t, err)
	require.Equal(t, "VND", qr.Currency)
	require.Equal(t, "00020101021238550010A000000727012500069704540111001234567890208QRIBFTTA53037045405500005802VN62120808SB4KM7QX63045235", qr.QRCode)
	require.Equal(t, uint16(0x29b1), vietQRChecksum("123456789"))

	for range 100 {
		code, err := GenerateVietQRReference("SB")
		require.NoError(t, err)
		require.True(t, IsVietQRReference(code))
		require.Equal(t, "SB", code[:2])
	}
}

func TestVietQRRequiresApprovedBeneficiary(t *testing.T) {
	publicKey, _, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	der, err := x509.MarshalPKIXPublicKey(publicKey)
	require.NoError(t, err)
	t.Setenv("BANK_WEBHOOK_SITE_ID", "shop2")
	t.Setenv("BANK_WEBHOOK_ORDER_PREFIX", "SB")
	t.Setenv("BANK_WEBHOOK_PUBLIC_KEY", base64.StdEncoding.EncodeToString(der))
	t.Setenv("BANK_VIETQR_BENEFICIARY_BIN", "970454")
	t.Setenv("BANK_VIETQR_BENEFICIARY_ACCOUNT", "00123456789")
	config := map[string]string{"bankBin": "970454", "accountNumber": "00123456789", "usdToVnd": "25000"}
	_, err = NewVietQR(config)
	require.NoError(t, err)

	config["accountNumber"] = "123456789"
	_, err = NewVietQR(config)
	require.ErrorContains(t, err, "must match")
	config["accountNumber"] = "00123456789"
	t.Setenv("BANK_VIETQR_BENEFICIARY_ACCOUNT", "")
	_, err = NewVietQR(config)
	require.ErrorContains(t, err, "BANK_VIETQR_BENEFICIARY_ACCOUNT")
}

func TestBankWebhookVerifiesRawBodyAndSite(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	der, err := x509.MarshalPKIXPublicKey(publicKey)
	require.NoError(t, err)
	key := base64.StdEncoding.EncodeToString(der)
	webhook, err := newBankWebhook("shop2", "SB", key)
	require.NoError(t, err)
	now := time.Unix(1798344000, 0)
	body := []byte(`{"id":"FT26361000000-9f2a1c0b7d3e4a55","direction":"in","amount":50000,"balance":1250000,"occurredAt":1798344000,"memo":"SB4KM7QX chuyen tien","code":"SB4KM7QX","balanceOk":true}`)
	sign := func(ts, site string, raw []byte) string {
		return base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, append([]byte(fmt.Sprintf("%s.%s.", ts, site)), raw...)))
	}
	ts := strconv.FormatInt(now.Unix(), 10)
	sig := sign(ts, "shop2", body)
	event, err := webhook.Verify(ts, sig, body, now)
	require.NoError(t, err)
	require.Equal(t, int64(50000), event.Amount)
	require.Equal(t, "SB4KM7QX", event.Code)
	require.True(t, event.BalanceOK)

	_, err = webhook.Verify(ts, sig, append(body, ' '), now)
	require.ErrorIs(t, err, ErrBankWebhookAuthentication)
	_, err = webhook.Verify(ts, sign(ts, "other", body), body, now)
	require.ErrorIs(t, err, ErrBankWebhookAuthentication)
	_, err = webhook.Verify(ts, sig, body, now.Add(301*time.Second))
	require.ErrorIs(t, err, ErrBankWebhookAuthentication)
	_, err = webhook.Verify(ts, sig, body, now.Add(-301*time.Second))
	require.ErrorIs(t, err, ErrBankWebhookAuthentication)
	invalid := []byte(`{"id":"FT1","direction":"in","amount":50.5}`)
	_, err = webhook.Verify(ts, sign(ts, "shop2", invalid), invalid, now)
	require.ErrorIs(t, err, ErrBankWebhookPayload)
}
