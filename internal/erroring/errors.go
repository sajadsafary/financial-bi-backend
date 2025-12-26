package erroring

import (
	"errors"
	"fmt"
	"net/http"
	"runtime"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/shopspring/decimal"
)

var (
	ErrUnauthorized                               = newGeneral("unauthorized", typeUnauthorized, http.StatusUnauthorized)
	ErrForbidden                                  = newGeneral("forbidden", typeForbidden, http.StatusForbidden)
	ErrTooManyAttempts                            = newGeneral("too-many-attempts", typeError, http.StatusTooManyRequests)
	ErrRoleInvalidName                            = errors.New("invalid role name")
	ErrRoleNotSet                                 = newGeneral("role-not-set", typeError, http.StatusBadRequest)
	ErrUserAlreadyHasThisRole                     = newGeneral("already-has-role", typeError, http.StatusBadRequest)
	ErrRoleAlreadyHasThisPermission               = errors.New("permission for role already exists")
	ErrTransactionInvalidType                     = errors.New("invalid type")
	ErrInvalidJalaliTime                          = errors.New("invalid jalali time")
	ErrUserEqual                                  = newGeneral("user-id-equal", typeError, http.StatusBadRequest)
	ErrUserTokenInvalidRefreshToken               = newGeneral("auth.invalid-refresh-token", typeError, http.StatusUnauthorized)
	ErrPhoneNumberRateLimit                       = newGeneral("auth.phone-number-rate-limit", typeError, http.StatusBadRequest)
	ErrIPRateLimit                                = newGeneral("auth.ip-rate-limit", typeError, http.StatusBadRequest)
	ErrOtpExpired                                 = newGeneral("auth.otp-expired", typeExpiredOtp, http.StatusBadRequest)
	ErrRemainingOtpDelay                          = newGeneral("auth.remaining-otp-delay", typeError, http.StatusBadRequest)
	ErrOtpMismatched                              = newGeneral("auth.otp-mismatched", typeError, http.StatusBadRequest)
	ErrProfileAlreadyCompleted                    = newGeneral("user.profile-already-completed", typeError, http.StatusBadRequest)
	ErrProfileDuplicateNationalCode               = newGeneral("user.profile-duplicate-national-code", typeError, http.StatusBadRequest)
	ErrNationalCodeNotMatchWithMobile             = newGeneral("user.national-code-mobile-mismatch", typeError, http.StatusBadRequest)
	ErrNationalCodeNotMatchWithBirthDate          = newGeneral("user.national-code-birthdate-mismatch", typeError, http.StatusBadRequest)
	ErrNationalCodeNotMatchWithBankCard           = newGeneral("user.national-code-bank-card-mismatch", typeError, http.StatusBadRequest)
	ErrShahkarUnavailable                         = errors.New("shahkar is unavailable")
	ErrNeedMinKYCLevelONE                         = newGeneral("user.insufficient-kyc-level-One", typeInsufficientKYCLevel, http.StatusBadRequest)
	ErrInsufficientKYCLevelTwo                    = newGeneral("user.insufficient-kyc-level-Two", typeInsufficientKYCLevel, http.StatusBadRequest)
	ErrInvalidCardNumber                          = newGeneral("user.invalid-card-number", typeError, http.StatusBadRequest)
	ErrCardNumberToIban                           = newGeneral("user.card-number-to-iban", typeError, http.StatusBadRequest)
	ErrMinBankCards                               = newGeneral("user.min-bank-cards", typeError, http.StatusBadRequest)
	ErrMaxAddresses                               = newGeneral("user.max-addresses", typeError, http.StatusBadRequest)
	ErrDigitalOrderMismatchPrice                  = newGeneral("digital-order.mismatch-price", typeError, http.StatusBadRequest)
	ErrDigitalOrderMismatchTotal                  = newGeneral("digital-order.mismatch-total", typePriceMisMatch, http.StatusBadRequest)
	ErrDigitalOrderInsufficientCustomerGrams      = newGeneral("digital-order.insufficient-customer-grams", typeError, http.StatusBadRequest)
	ErrDigitalOrderInsufficientTreasurerRial      = newGeneral("digital-order.insufficient-treasurer-rial", typeError, http.StatusBadRequest)
	ErrDigitalOrderInsufficientTreasurerGrams     = newGeneral("digital-order.insufficient-treasurer-grams", typeError, http.StatusBadRequest)
	ErrDigitalOrderInvalidCalculationInput        = newGeneral("digital-order.invalid-calculation-input", typeError, http.StatusBadRequest)
	ErrDigitalOrderBuyDisable                     = newGeneral("digital-order.buy-disable", typeError, http.StatusBadRequest)
	ErrDigitalOrderSellDisable                    = newGeneral("digital-order.sell-disable", typeError, http.StatusBadRequest)
	ErrPaymentInvalid                             = newGeneral("payment.invalid", typeError, http.StatusBadRequest)
	ErrPaymentBankGatewayNotfound                 = newGeneral("payment.bank-gateway-notfound", typeError, http.StatusNotFound)
	ErrPhysicalProductHistoryInvalidCreateInput   = newGeneral("physical-product.invalid-history-input", typeError, http.StatusBadRequest)
	ErrPhysicalOrderInsufficient                  = newGeneral("physical-order.insufficient-product", typeError, http.StatusBadRequest)
	ErrPhysicalProductHistoryInvalidPublishStatus = newGeneral("physical-product.invalid-publish-status", typeError, http.StatusBadRequest)
	ErrPhysicalOrderInvalidQty                    = newGeneral("physical-order.invalid-quantity", typeError, http.StatusBadRequest)
	ErrPhysicalOrderDailyLimit                    = newGeneral("physical-order.daily-limit", typeError, http.StatusBadRequest)
	ErrPhysicalOrderInvalidDate                   = newGeneral("physical-order.invalid-date", typeError, http.StatusBadRequest)
	ErrPhysicalOrderInvalidItem                   = newGeneral("physical-order.invalid-item", typeError, http.StatusBadRequest)
	ErrPhysicalOrderInvalidStatus                 = errors.New("physical order invalid status")
	ErrShipperNotSupportedDestination             = newGeneral("physical-order.not-supported-destination", typeError, http.StatusBadRequest)
	ErrShipperNotSupportedProductValue            = newGeneral("physical-order.not-supported-product-value", shippingInsuranceLimit, http.StatusBadRequest)
	ErrPriceConfigInvalidInput                    = newGeneral("price.invalid-config-input", typeError, http.StatusBadRequest)
	ErrUserAlreadyExist                           = newGeneral("user.user-already-exists", typeError, http.StatusBadRequest)
	ErrContactSupportAlreadySubmitted             = newGeneral("auth.contact-support-already-submitted", typeError, http.StatusBadRequest)
	ErrDiscountCodeInvalid                        = newGeneral("discount-code.invalid-code", typeError, http.StatusBadRequest)
	ErrDiscountCodeViolateFirstPurchase           = newGeneral("discount-code.violate-first-purchase", typeError, http.StatusBadRequest)
	ErrDiscountCodeViolateValidTime               = newGeneral("discount-code.violate-valid-time", typeError, http.StatusBadRequest)
	ErrDiscountCodeViolateForBar                  = newGeneral("discount-code.violate-for-bar", typeError, http.StatusBadRequest)
	ErrDiscountCodeViolateForBullet               = newGeneral("discount-code.violate-for-bullet", typeError, http.StatusBadRequest)
	ErrWalletOperationInvalidAmount               = newGeneral("wallet.invalid-amount", typeError, http.StatusBadRequest)
	ErrNotAcceptTermsAndConditions                = newGeneral("user.not-accept-terms-and-conditions", typeError, http.StatusBadRequest)
	ErrSiblingsMissingTrackingCode                = newGeneral("physical-order.sibling-missing-tracking-code", typeError, http.StatusBadRequest)
)

func ErrMultipleOfBulletBuyQty(m uint) customError {
	return InvalidAmount{
		Num:       decimal.NewFromInt(int64(m)),
		Factor:    decimal.NewFromInt(1),
		MessageID: "physical-order.multiple-of-bullet",
	}
}

func ErrMaxDecreaseProductStock(m decimal.Decimal) customError {
	return InvalidAmount{
		Num:       m,
		Factor:    decimal.NewFromInt(1),
		MessageID: "physical-product.insufficient-stock",
	}
}

func ErrBuyDigitalSilverMinAmount(min decimal.Decimal) customError {
	return InvalidAmount{
		Num:       min,
		Factor:    decimal.NewFromInt(1),
		MessageID: "digital-order.minimum-buy-amount",
	}
}

func ErrSellDigitalSilverMinAmount(min decimal.Decimal) customError {
	return InvalidAmount{
		Num:       min,
		Factor:    decimal.NewFromInt(1),
		MessageID: "digital-order.minimum-sell-amount",
	}
}

func ErrSilverBuyOrderDailyLimit(gram decimal.Decimal) customError {
	return InvalidAmount{
		Num:       gram,
		Factor:    decimal.NewFromInt(1),
		MessageID: "digital-order.daily-buy-limit",
	}
}

func ErrSilverSellOrderDailyLimit(gram decimal.Decimal) customError {
	return InvalidAmount{
		Num:       gram,
		Factor:    decimal.NewFromInt(1),
		MessageID: "digital-order.daily-sell-limit",
	}
}

func ErrPaymentMinAmount(min decimal.Decimal) customError {
	return InvalidAmount{
		Num:       min,
		Factor:    decimal.NewFromInt(10000),
		MessageID: "payment.min-amount",
	}
}

func ErrPaymentMaxAmount(max decimal.Decimal) customError {
	return InvalidAmount{
		Num:       max,
		Factor:    decimal.NewFromInt(10000000),
		MessageID: "payment.max-amount",
	}
}

func ErrDiscountViolateMaxUsagePerUser(usage uint) customError {
	return InvalidAmount{
		Num:       decimal.NewFromInt(int64(usage)),
		Factor:    decimal.NewFromInt(1),
		MessageID: "discount-code.violate-max-usage-per-user",
	}
}

func ErrDiscountCodeViolateMinOrderRial(minAmount decimal.Decimal) customError {
	return InvalidAmount{
		Num:       minAmount,
		Factor:    decimal.NewFromInt(10),
		MessageID: "discount-code.violate-min-order-rial",
	}
}

type customError interface {
	error
	response(l *i18n.Localizer) *ErrorResponse
}

type reportError struct {
	Err   error
	stack []uintptr
}

func NewReportError(format string, a ...any) reportError {
	pcs := make([]uintptr, 100)
	runtime.Callers(2, pcs)
	return reportError{
		Err:   fmt.Errorf(format, a...),
		stack: pcs,
	}
}

func (e reportError) Error() string {
	return e.Err.Error()
}

func (e reportError) StackFrames() []uintptr {
	return e.stack
}

type AlreadyExists struct {
	Entity string
}

func (e AlreadyExists) Error() string {
	return fmt.Sprintf("%v already exists", e.Entity)
}

func (e AlreadyExists) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeError,
		Message: localizeErrorMessage(
			l,
			"already-exists",
			map[string]string{"entity": e.Entity},
		),
		Metadata:   map[string]any{"default": e.Error()},
		StatusCode: http.StatusBadRequest,
	}
}

type ProviderBadRequest struct {
	Message error
}

func (e ProviderBadRequest) Error() string {
	return fmt.Sprintf("%v", e.Message)
}

func (e ProviderBadRequest) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeError,
		Message: localizeErrorMessage(
			l,
			"provider-bad-request",
			map[string]string{"message": e.Message.Error()},
		),
		Metadata:   map[string]any{"default": e.Error()},
		StatusCode: http.StatusNotAcceptable,
	}
}

type NotFound struct {
	Entity string
}

func (e NotFound) Error() string {
	return fmt.Sprintf("%v not found", e.Entity)
}

func (e NotFound) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeNotFound,
		Message: localizeErrorMessage(
			l,
			"entity-not-found",
			map[string]string{"entity": e.Entity},
		),
		Metadata:   map[string]any{"default": e.Error()},
		StatusCode: http.StatusNotFound,
	}
}

type Required struct {
	Field string
}

func (e Required) Error() string {
	return fmt.Sprintf("%v is required", e.Field)
}

func (e Required) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeValidation,
		Message: localizeErrorMessage(
			l,
			"required",
			map[string]string{"field": e.Field},
		),
		Metadata:   map[string]any{"default": e.Error()},
		StatusCode: http.StatusBadRequest,
	}
}

type BadRequest struct {
	Fields []string
}

func (e BadRequest) Error() string {
	return errors.New("bad request").Error()
}

func (e BadRequest) response(l *i18n.Localizer) *ErrorResponse {
	m := make(map[string]any)
	for _, fName := range e.Fields {
		m[fName] = []ErrorResponse{
			{
				ErrorType: typeError,
				Message:   localizeErrorMessage(l, "validation.general", nil),
				Metadata:  nil,
			},
		}
	}
	return &ErrorResponse{
		ErrorType:  typeValidation,
		Message:    localizeErrorMessage(l, "validation.error", nil),
		Metadata:   m,
		StatusCode: http.StatusBadRequest,
	}
}

type IllegalQueryParameter struct {
	Param string
}

func (i IllegalQueryParameter) Error() string {
	return fmt.Sprintf("illegal query parameter: %s", i.Param)
}

func (i IllegalQueryParameter) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeError,
		Message: localizeErrorMessage(
			l,
			"illegal-query-parameter",
			map[string]string{"param": i.Param},
		),
		Metadata:   map[string]any{"default": i.Error()},
		StatusCode: http.StatusBadRequest,
	}
}

type general struct {
	messageID string
	code      int
	errorType string
}

func (e general) Error() string {
	return e.messageID
}

func (e general) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: e.errorType,
		Message: localizeErrorMessage(
			l,
			e.messageID,
			nil,
		),
		Metadata:   nil,
		StatusCode: e.code,
	}
}

func newGeneral(key, t string, code int) general {
	return general{
		messageID: key,
		code:      code,
		errorType: t,
	}
}

type InvalidAmount struct {
	Num       decimal.Decimal
	Factor    decimal.Decimal
	MessageID string
}

func (e InvalidAmount) Error() string {
	return fmt.Sprintf("amount is invalid: %s", e.Num)
}

func (e InvalidAmount) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeError,
		Message: localizeErrorMessage(
			l,
			e.MessageID,
			map[string]string{"num": e.Num.Div(e.Factor).String()},
		),
		Metadata:   map[string]any{"num": e.Num},
		StatusCode: http.StatusBadRequest,
	}
}

func ErrUpdateProductNoChangeDetected(field string) customError {
	return InvalidField{
		Field:     field,
		MessageID: "physical-product.update-product-no-field-change",
	}
}

type InvalidField struct {
	Field     string
	MessageID string
}

func (e InvalidField) Error() string {
	return fmt.Sprintf("%s value has not changed", e.Field)
}

func (e InvalidField) response(l *i18n.Localizer) *ErrorResponse {
	return &ErrorResponse{
		ErrorType: typeError,
		Message: localizeErrorMessage(
			l,
			e.MessageID,
			map[string]string{"field": e.Field},
		),
		Metadata:   map[string]any{"field": e.Field},
		StatusCode: http.StatusBadRequest,
	}
}
