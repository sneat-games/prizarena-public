package prizarena

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"io"
	"net/http"
	"net/url"
)

func (apiClient httpApiClient) get(endpoint string, params url.Values, response interface{}) (err error) {
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}
	return apiClient.rpc("GET", endpoint, nil, response)
}

func (apiClient httpApiClient) post(endpoint string, reqData interface{}, response interface{}) (err error) {
	var reqBody bytes.Buffer
	if err = json.NewEncoder(&reqBody).Encode(reqData); err != nil {
		return errors.WithMessage(err, "failed to encode request data")
	}
	return apiClient.rpc("POST", endpoint, &reqBody, response)
}

func (apiClient httpApiClient) rpc(method, endpoint string, requestBody io.Reader, response interface{}) (err error) {
	var (
		req  *http.Request
		resp *http.Response
	)
	req, err = http.NewRequest(method, apiClient.server+endpoint, requestBody)
	if err != nil {
		return errors.WithMessage(err, "failed to create request")
	}
	req.Header.Add("Content-Type", contentTypeJson)
	{
		credentials := fmt.Sprintf("%v:%v", apiClient.gameID, apiClient.token)
		req.Header.Add("Authorization", "Basic "+base64.URLEncoding.EncodeToString([]byte(credentials)))
	}

	if resp, err = apiClient.httpClient.Do(req); err != nil {
		return
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
		if err = json.NewDecoder(resp.Body).Decode(response); err != nil {
			err = errors.WithMessage(err, "failed to decode response with OK status code as JSON")
			return
		}
	case http.StatusUnauthorized:
		err = ErrUnauthorized
		return
	case http.StatusForbidden:
		err = ErrForbidden
		return
	case http.StatusInternalServerError, http.StatusBadRequest:
		errResp := ErrorResponse{}
		if resp.ContentLength > 0 {
			if err = json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
				err = errors.WithMessage(err, fmt.Sprintf("failed to decode response with status code %v as JSON", resp.StatusCode))
				return
			}
		} else {
			errResp.Code = fmt.Sprintf("HTTP_STATUS=%v", resp.StatusCode)
		}
		switch resp.StatusCode {
		case http.StatusBadRequest:
			err = ErrBadRequest{apiError: apiError(errResp)}
			return
		case http.StatusInternalServerError:
			err = ErrInternalServerError{apiError: apiError(errResp)}
			return
		default:
			err = apiError(errResp)
		}
	default:
		err := apiError{Code: fmt.Sprintf("HTTP_STATUS=%v", resp.StatusCode)}
		if resp.ContentLength > 0 {
			var buf bytes.Buffer
			if _, readErr := buf.ReadFrom(resp.Body); readErr != nil {
				return errors.WithMessage(readErr, err.Code)
			}
			err.Message = buf.String()
		}
		return err
	}
	return

}
