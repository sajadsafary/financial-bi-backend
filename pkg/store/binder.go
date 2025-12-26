package store

import (
	"financial-bi/internal/erroring"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/fatih/structs"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	ptime "github.com/yaa110/go-persian-calendar"
)

type Binder struct {
	binder   *echo.DefaultBinder
	validate *validator.Validate
}

func NewBinder() *Binder {
	return &Binder{
		binder:   &echo.DefaultBinder{},
		validate: customValidator(),
	}
}

func (b *Binder) Bind(i any, c echo.Context) error {
	if err := b.binder.Bind(i, c); err != nil {
		return err
	}
	if err := b.validateQuery(i, c); err != nil {
		return err
	}
	if err := b.validate.Struct(i); err != nil {
		return err
	}
	return nil
}

type validQueries map[string]struct{}

func (v validQueries) Has(p string) bool {
	_, ok := v[p]
	return ok
}

func (v validQueries) Set(p string) {
	v[p] = struct{}{}
}

func (b *Binder) validateQuery(i any, c echo.Context) error {
	v := make(validQueries)
	b.generateValidQueries(structs.New(i).Fields(), v)
	for param := range c.QueryParams() {
		if !v.Has(param) {
			return erroring.IllegalQueryParameter{Param: param}
		}
	}
	return nil
}

func (b *Binder) generateValidQueries(fileds []*structs.Field, v validQueries) {
	for _, field := range fileds {
		v.Set(field.Tag("query"))
		isStruct := field.Kind() == reflect.Kind(25)
		if isStruct {
			b.generateValidQueries(field.Fields(), v)
		}
	}
}

func customValidator() *validator.Validate {
	validate := validator.New()

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		jsons := strings.SplitN(fld.Tag.Get("json"), ",", 2)
		if len(jsons) > 0 {
			name := jsons[0]
			if name != "-" {
				return name
			}
		}

		queries := strings.SplitN(fld.Tag.Get("query"), ",", 2)
		if len(queries) > 0 {
			return queries[0]
		}
		return ""
	})

	validate.RegisterCustomTypeFunc(func(field reflect.Value) any {
		if valuer, ok := field.Interface().(decimal.Decimal); ok {
			return valuer.String()
		}
		return nil
	}, decimal.Decimal{})

	if err := validate.RegisterValidation("dgt", func(fl validator.FieldLevel) bool {
		data, ok := fl.Field().Interface().(string)
		if !ok {
			return false
		}
		value, err := decimal.NewFromString(data)
		if err != nil {
			return false
		}
		baseValue, err := decimal.NewFromString(fl.Param())
		if err != nil {
			return false
		}
		return value.GreaterThan(baseValue)
	}); err != nil {
		panic(err)
	}
	if err := validate.RegisterValidation("dlt", func(fl validator.FieldLevel) bool {
		data, ok := fl.Field().Interface().(string)
		if !ok {
			return false
		}
		value, err := decimal.NewFromString(data)
		if err != nil {
			return false
		}
		baseValue, err := decimal.NewFromString(fl.Param())
		if err != nil {
			return false
		}
		return value.LessThan(baseValue)
	}); err != nil {
		panic(err)
	}
	if err := validate.RegisterValidation("dgte", func(fl validator.FieldLevel) bool {
		data, ok := fl.Field().Interface().(string)
		if !ok {
			return false
		}
		value, err := decimal.NewFromString(data)
		if err != nil {
			return false
		}
		baseValue, err := decimal.NewFromString(fl.Param())
		if err != nil {
			return false
		}
		return value.GreaterThanOrEqual(baseValue)
	}); err != nil {
		panic(err)
	}
	if err := validate.RegisterValidation("dlte", func(fl validator.FieldLevel) bool {
		data, ok := fl.Field().Interface().(string)
		if !ok {
			return false
		}
		value, err := decimal.NewFromString(data)
		if err != nil {
			return false
		}
		baseValue, err := decimal.NewFromString(fl.Param())
		if err != nil {
			return false
		}
		return value.LessThanOrEqual(baseValue)
	}); err != nil {
		panic(err)
	}

	// Register the new validator for decimal limitation
	validate.RegisterValidation("dgtfield", validateGreaterThanStrDec)

	// Register the new validator for Iranian national code
	validate.RegisterValidation("nationalCode", validateNationalCode)

	// Validate characters are english(including space)
	validate.RegisterValidation("enChar", validateEnChar)

	// Validate Remaining Expiration Months are greater than a number
	validate.RegisterValidation("expMonthGt", validateExpMonthGt)

	// Validate string must be start with 09 and is 11 digit
	validate.RegisterValidation("phoneNumber", validatePhoneNumber)

	// Validate Birthdate
	validate.RegisterValidation("birthdate", validateBirthdate)

	// Register validation to restrict number of decimal places
	validate.RegisterValidation("decimal", decimalValidator)

	// Validate time.Duration
	validate.RegisterValidation("duration", durationValidator)

	return validate
}

func validateGreaterThanStrDec(fl validator.FieldLevel) bool {
	max, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	maxD, err := decimal.NewFromString(max)
	if err != nil {
		return false
	}
	min := fl.Param()
	field := fl.Parent().FieldByName(min)
	minAmount, ok := field.Interface().(decimal.Decimal)
	if !ok {
		return false
	}
	return maxD.GreaterThan(minAmount)
}

func validateNationalCode(fl validator.FieldLevel) bool {
	code := fl.Field().Interface().(string)
	icode, err := strconv.Atoi(code)
	if err != nil {
		return false
	}

	if len(code) < 8 || icode == 0 {
		return false
	}

	code = ("0000" + code)[len(code)+4-10:]
	jcode, err := strconv.Atoi(code[3:9])
	if err != nil || jcode == 0 {
		return false
	}

	ccode, err := strconv.Atoi(code[9:10])
	if err != nil {
		return false
	}

	scode := 0
	for i := range 9 {
		temp, err := strconv.Atoi(code[i : i+1])
		if err != nil || temp < 0 {
			return false
		}
		scode += temp * (10 - i)
	}
	scode = scode % 11
	return (scode < 2 && ccode == scode) || (scode >= 2 && ccode == (11-scode))
}

func validateEnChar(fl validator.FieldLevel) bool {
	value, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	for _, c := range value {
		if !unicode.IsLetter(c) && !unicode.IsSpace(c) {
			return false
		}
	}
	isValid, _ := regexp.MatchString("^[ A-Za-z0-9_@./#&+-]*$", value)

	return isValid
}

func validateExpMonthGt(fl validator.FieldLevel) bool {
	dateString := fl.Field().String()
	minMonths := fl.Param()

	expiration, err := time.Parse(time.DateOnly, dateString)
	if err != nil {
		return false
	}

	minMonthsInt, err := strconv.Atoi(minMonths)
	if err != nil {
		return false
	}

	date := time.Now().AddDate(0, minMonthsInt, 0)

	return expiration.After(date)
}

var mobileValidator = regexp.MustCompile(`^09\d{9}$`)

func validatePhoneNumber(fl validator.FieldLevel) bool {
	dataString := fl.Field().String()

	return mobileValidator.MatchString(dataString)
}

func validateBirthdate(fl validator.FieldLevel) bool {
	date := fl.Field().Interface().(string)
	parts := strings.Split(date, "/")
	if len(parts) != 3 {
		return false
	}
	year, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	month, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}
	day, err := strconv.Atoi(parts[2])
	if err != nil {
		return false
	}
	t := ptime.Date(year, ptime.Month(month), day, 0, 0, 0, 0, nil)
	if t.Year() != year ||
		t.Month() != ptime.Month(month) ||
		t.Day() != day {
		return false
	}
	return t.Time().Before(time.Now())
}

func decimalValidator(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	param := fl.Param()

	d, err := decimal.NewFromString(val)
	if err != nil {
		return false
	}

	n, err := strconv.Atoi(param)
	if err != nil {
		return false
	}
	rounded := d.Round(int32(n))
	return d.Equal(rounded)
}

func durationValidator(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	param := fl.Param()

	duration, err := time.ParseDuration(val)
	if err != nil {
		return false
	}

	parts := strings.Split(param, ":")
	if len(parts) != 2 {
		return false
	}

	op := parts[0]
	refDurationStr := parts[1]

	refDuration, err := time.ParseDuration(refDurationStr)
	if err != nil {
		return false
	}

	switch op {
	case "gt":
		return duration > refDuration
	case "gte":
		return duration >= refDuration
	case "lt":
		return duration < refDuration
	case "lte":
		return duration <= refDuration
	case "eq":
		return duration == refDuration
	default:
		return false
	}
}
