package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
)

// uploadWords are the messages of an upload route ("image" or "file").
type uploadWords struct {
	missing, unreadable, notMultipart string
	tooLarge                          func(max int64) string
}

var imageUpload = uploadWords{
	missing: "Choose an image to upload.", unreadable: "The file could not be read.", notMultipart: "Upload the image as multipart/form-data.",
	tooLarge: func(max int64) string { return fmt.Sprintf("Choose an image smaller than %d MB.", max>>20) },
}

// fileUpload is for documents (tax forms).
var fileUpload = uploadWords{
	missing: "Choose a file to upload.", unreadable: "The file could not be read.", notMultipart: "Upload the file as multipart/form-data.",
	tooLarge: func(max int64) string { return fmt.Sprintf("Choose a file smaller than %d MB.", max>>20) },
}

// readUpload reads one multipart image field, bounded by max bytes. The
// declared content type and file name are ignored: services sniff and
// re-encode the content.
func readUpload(c echo.Context, field string, max int64) ([]byte, map[string]string, error) {
	return readMultipart(c, field, max, imageUpload)
}

// readMultipart reads one multipart file field and the form's text values.
func readMultipart(c echo.Context, field string, max int64, w uploadWords) ([]byte, map[string]string, error) {
	r := c.Request()
	r.Body = http.MaxBytesReader(c.Response(), r.Body, max+64*1024)
	if err := r.ParseMultipartForm(max + 64*1024); err != nil {
		return nil, nil, uploadError(err, max, w)
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	file, header, err := r.FormFile(field)
	if err != nil {
		return nil, nil, apperror.Validation(map[string]string{field: w.missing})
	}
	defer file.Close()
	if header.Size > max {
		return nil, nil, apperror.PayloadTooLarge(w.tooLarge(max))
	}
	data, err := io.ReadAll(io.LimitReader(file, max+1))
	if err != nil {
		return nil, nil, apperror.Validation(map[string]string{field: w.unreadable})
	}
	if int64(len(data)) > max {
		return nil, nil, apperror.PayloadTooLarge(w.tooLarge(max))
	}
	values := map[string]string{}
	for k, v := range r.MultipartForm.Value {
		if len(v) > 0 {
			values[k] = v[0]
		}
	}
	return data, values, nil
}

func uploadError(err error, max int64, w uploadWords) error {
	var maxBytes *http.MaxBytesError
	if errors.As(err, &maxBytes) {
		return apperror.PayloadTooLarge(w.tooLarge(max))
	}
	return apperror.BadRequest(w.notMultipart)
}

// optionalBool parses ?name=true|false.
func optionalBool(c echo.Context, name string) (*bool, error) {
	switch c.QueryParam(name) {
	case "":
		return nil, nil
	case "true", "1":
		v := true
		return &v, nil
	case "false", "0":
		v := false
		return &v, nil
	}
	return nil, apperror.Validation(map[string]string{name: "Use true or false."})
}
