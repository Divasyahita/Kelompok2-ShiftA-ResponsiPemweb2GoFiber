package response

import "github.com/gofiber/fiber/v3"

type Error struct {
	Status int
	Pesan  string
	Errors map[string]string
}

func (e *Error) Error() string { return e.Pesan }

func New(status int, pesan string) *Error { return &Error{Status: status, Pesan: pesan} }

func BadRequest(pesan string) *Error   { return New(fiber.StatusBadRequest, pesan) }
func Unauthorized(pesan string) *Error { return New(fiber.StatusUnauthorized, pesan) }
func Forbidden(pesan string) *Error    { return New(fiber.StatusForbidden, pesan) }
func NotFound(pesan string) *Error     { return New(fiber.StatusNotFound, pesan) }

func Invalid(errs map[string]string) *Error {
	return &Error{Status: fiber.StatusUnprocessableEntity, Pesan: "Data yang dikirim tidak valid.", Errors: errs}
}

func InvalidField(field, pesan string) *Error {
	return Invalid(map[string]string{field: pesan})
}

func send(c fiber.Ctx, status int, pesan string, data, meta any) error {
	body := fiber.Map{"sukses": true, "pesan": pesan}
	if data != nil {
		body["data"] = data
	}
	if meta != nil {
		body["meta"] = meta
	}
	return c.Status(status).JSON(body)
}

func OK(c fiber.Ctx, pesan string, data any) error { return send(c, fiber.StatusOK, pesan, data, nil) }
func Created(c fiber.Ctx, pesan string, data any) error {
	return send(c, fiber.StatusCreated, pesan, data, nil)
}
func OKMeta(c fiber.Ctx, pesan string, data, meta any) error {
	return send(c, fiber.StatusOK, pesan, data, meta)
}

func ErrorHandler(c fiber.Ctx, err error) error {
	if e, ok := err.(*Error); ok {
		body := fiber.Map{"sukses": false, "pesan": e.Pesan}
		if e.Errors != nil {
			body["errors"] = e.Errors
		}
		return c.Status(e.Status).JSON(body)
	}
	if fe, ok := err.(*fiber.Error); ok && fe.Code < 500 {
		pesan := fe.Message
		switch fe.Code {
		case fiber.StatusNotFound:
			pesan = "Sumber daya tidak ditemukan."
		case fiber.StatusMethodNotAllowed:
			pesan = "Metode tidak diizinkan."
		case fiber.StatusRequestEntityTooLarge:
			pesan = "Ukuran permintaan terlalu besar."
		}
		return c.Status(fe.Code).JSON(fiber.Map{"sukses": false, "pesan": pesan})
	}

	println("[ERROR]", c.Method(), c.Path(), err.Error())
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"sukses": false,
		"pesan":  "Terjadi kesalahan pada server.",
	})
}
