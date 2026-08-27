package executor

import (
	"context"
	"net/http"
)

func codexTransportErr(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx != nil {
		if errContext := ctx.Err(); errContext != nil {
			return errContext
		}
	}
	return statusErr{code: http.StatusServiceUnavailable, msg: err.Error()}
}
