package provider

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const vietQRAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

var (
	vietQRReferencePattern = regexp.MustCompile(`^[A-Z]{2}[23456789ABCDEFGHJKMNPQRSTUVWXYZ]{6}$`)
	vietQRBINPattern       = regexp.MustCompile(`^[0-9]{6}$`)
	vietQRAccountPattern   = regexp.MustCompile(`^[0-9]{1,25}$`)
	vietQRPrefixPattern    = regexp.MustCompile(`^[A-Z]{2}$`)
)

type VietQR struct {
	bankBIN       string
	accountNumber string
}

func NewVietQR(config map[string]string) (*VietQR, error) {
	bin, account := strings.TrimSpace(config["bankBin"]), strings.TrimSpace(config["accountNumber"])
	approvedBIN := strings.TrimSpace(os.Getenv("BANK_VIETQR_BENEFICIARY_BIN"))
	approvedAccount := strings.TrimSpace(os.Getenv("BANK_VIETQR_BENEFICIARY_ACCOUNT"))
	if !vietQRBINPattern.MatchString(approvedBIN) || !vietQRAccountPattern.MatchString(approvedAccount) {
		return nil, infraerrors.ServiceUnavailable("VIETQR_BENEFICIARY_NOT_CONFIGURED",
			"configure BANK_VIETQR_BENEFICIARY_BIN and BANK_VIETQR_BENEFICIARY_ACCOUNT with the account monitored by the bank worker")
	}
	if bin != approvedBIN || account != approvedAccount {
		return nil, infraerrors.BadRequest("VIETQR_BENEFICIARY_MISMATCH",
			"VietQR beneficiary must match the account approved in the deployment configuration")
	}
	if VietQRExchangeRate(config) <= 0 {
		return nil, fmt.Errorf("VietQR requires a positive VND per USD exchange rate")
	}
	if _, err := BankWebhookFromEnv(); err != nil {
		return nil, err
	}
	return &VietQR{bankBIN: bin, accountNumber: account}, nil
}

func VietQRExchangeRate(config map[string]string) float64 {
	rate, err := strconv.ParseFloat(strings.TrimSpace(config["usdToVnd"]), 64)
	if err != nil || !(rate > 0 && rate <= 1e9) {
		return 0
	}
	return rate
}

func GenerateVietQRReference(prefix string) (string, error) {
	if !vietQRPrefixPattern.MatchString(prefix) {
		return "", fmt.Errorf("invalid VietQR site prefix")
	}
	for {
		var suffix [6]byte
		for i := range suffix {
			index, err := rand.Int(rand.Reader, big.NewInt(int64(len(vietQRAlphabet))))
			if err != nil {
				return "", err
			}
			suffix[i] = vietQRAlphabet[index.Int64()]
		}
		code := prefix + string(suffix[:])
		if IsVietQRReference(code) {
			return code, nil
		}
	}
}

func IsVietQRReference(code string) bool {
	return vietQRReferencePattern.MatchString(code) && strings.ContainsAny(code[2:], "23456789")
}

func (v *VietQR) Name() string        { return "VietQR" }
func (v *VietQR) ProviderKey() string { return payment.TypeVietQR }
func (v *VietQR) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeVietQR}
}

func (v *VietQR) CreatePayment(_ context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	amount, err := strconv.ParseInt(req.Amount, 10, 64)
	if err != nil || amount <= 0 || amount > payment.MaxVietQRAmount || !IsVietQRReference(req.OrderID) {
		return nil, fmt.Errorf("invalid VietQR amount or order reference")
	}
	beneficiary := vietQRTLV("00", v.bankBIN) + vietQRTLV("01", v.accountNumber)
	merchant := vietQRTLV("00", "A000000727") + vietQRTLV("01", beneficiary) + vietQRTLV("02", "QRIBFTTA")
	payload := vietQRTLV("00", "01") + vietQRTLV("01", "12") + vietQRTLV("38", merchant) +
		vietQRTLV("53", "704") + vietQRTLV("54", strconv.FormatInt(amount, 10)) + vietQRTLV("58", "VN") +
		vietQRTLV("62", vietQRTLV("08", req.OrderID)) + "6304"
	return &payment.CreatePaymentResponse{
		QRCode:   payload + fmt.Sprintf("%04X", vietQRChecksum(payload)),
		Currency: "VND",
	}, nil
}

func vietQRTLV(tag, value string) string {
	return fmt.Sprintf("%s%02d%s", tag, len(value), value)
}

// VietQR uses the EMV CRC-16/CCITT-FALSE checksum.
func vietQRChecksum(payload string) uint16 {
	crc := uint16(0xffff)
	for i := range len(payload) {
		crc ^= uint16(payload[i]) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func (v *VietQR) QueryOrder(context.Context, string) (*payment.QueryOrderResponse, error) {
	return &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}, nil
}

func (v *VietQR) VerifyNotification(context.Context, string, map[string]string) (*payment.PaymentNotification, error) {
	return nil, fmt.Errorf("VietQR notifications must use the bank webhook")
}

func (v *VietQR) Refund(context.Context, payment.RefundRequest) (*payment.RefundResponse, error) {
	return nil, fmt.Errorf("VietQR refunds require manual bank reconciliation")
}
