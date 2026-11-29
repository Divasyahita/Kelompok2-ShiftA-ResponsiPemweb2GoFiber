package validation

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"petcare/internal/response"
)

var v = func() *validator.Validate {
	x := validator.New()
	x.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	return x
}()

// Struct memvalidasi struct dan mengembalikan *response.Error (422) bila tidak valid.
func Struct(s any) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}
	ves, ok := err.(validator.ValidationErrors)
	if !ok {
		return response.BadRequest("Data tidak valid.")
	}
	out := make(map[string]string, len(ves))
	for _, fe := range ves {
		out[fe.Field()] = pesan(fe)
	}
	return response.Invalid(out)
}

func label(f string) string {
	return strings.ReplaceAll(f, "_", " ")
}

func pesan(fe validator.FieldError) string {
	f := label(fe.Field())
	switch fe.Tag() {
	case "required":
		return f + " wajib diisi."
	case "email":
		return "Format email tidak valid."
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s minimal %s karakter.", f, fe.Param())
		}
		return fmt.Sprintf("%s minimal %s.", f, fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s maksimal %s karakter.", f, fe.Param())
		}
		return fmt.Sprintf("%s maksimal %s.", f, fe.Param())
	case "gt":
		if fe.Param() == "0" {
			return f + " harus lebih dari 0."
		}
		return fmt.Sprintf("%s harus lebih dari %s.", f, fe.Param())
	case "gte":
		if fe.Param() == "0" {
			return f + " tidak boleh negatif."
		}
		return fmt.Sprintf("%s minimal %s.", f, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s.", f, strings.ReplaceAll(fe.Param(), "'", ""))
	case "datetime":
		if fe.Param() == "15:04" {
			return f + " harus berformat JJ:MM."
		}
		return f + " harus berformat TTTT-BB-HH."
	}
	return f + " tidak valid."
}
