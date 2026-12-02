package initdata

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const (
	_parseTestInitData = "query_id=AAHdF6IQAAAAAN0XohDhrOrc&user=%7B%22id%22%3A279058397%2C%22first_name%22%3A%22Vladislav%22%2C%22last_name%22%3A%22Kibenko%22%2C%22username%22%3A%22vdkfrost%22%2C%22language_code%22%3A%22ru%22%2C%22is_premium%22%3Atrue%7D&auth_date=1662771648&hash=c501b71e775f74ce10e377dea85a7ea24ecd640b223ea86dfe453e0eaed2e2b2&start_param=abc"
)

type testParse struct {
	initData    string
	expectedErr error
	expectedRes *InitData
}

var testsParse = []testParse{
	{
		initData:    _parseTestInitData + ";",
		expectedErr: ErrUnexpectedFormat,
	},
	{
		initData: _parseTestInitData,
		expectedRes: &InitData{
			QueryID: "AAHdF6IQAAAAAN0XohDhrOrc",
			User: &User{
				ID:           279058397,
				FirstName:    "Vladislav",
				LastName:     "Kibenko",
				Username:     "vdkfrost",
				LanguageCode: "ru",
				IsPremium:    true,
			},
			CanSendAfterRaw: 0,
			AuthDateRaw:     1662771648,
			StartParam:      "abc",
			Hash:            "c501b71e775f74ce10e377dea85a7ea24ecd640b223ea86dfe453e0eaed2e2b2",
		},
	},
}

func TestParse(t *testing.T) {
	for _, test := range testsParse {
		if data, err := Parse(test.initData); !errors.Is(err, test.expectedErr) {
			t.Errorf("expected error to be %q. \nReceived %q", test.expectedErr, err)
		} else if !reflect.DeepEqual(data, test.expectedRes) {
			t.Errorf("expected result to be %+v. \nReceived %+v", test.expectedRes, data)
		}
	}
}

func TestParseErrorNamesProperty(t *testing.T) {
	for _, test := range []struct {
		initData string
		property string
	}{
		{"auth_date=abc", `"auth_date"`},
		{"auth_date=1e3", `"auth_date"`},
		{"chat_instance=abc", `"chat_instance"`},
		{"AUTH_DATE=abc", `"AUTH_DATE"`},
		{"user=not%20json", `"user"`},
		{"user=1", `"user"`},
		{"hash=123", `"hash"`},
	} {
		_, err := Parse(test.initData)
		if !errors.Is(err, ErrUnexpectedFormat) {
			t.Errorf("Parse(%q) error = %v, want %v", test.initData, err, ErrUnexpectedFormat)
			continue
		}
		if !strings.Contains(err.Error(), "property "+test.property) {
			t.Errorf("Parse(%q) error = %q, want it to name property %s", test.initData, err, test.property)
		}
	}

	// A string which can not be stored in a numeric property is reported the
	// same way encoding/json reports it.
	_, err := Parse("auth_date=abc")
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("Parse error = %v, want *json.UnmarshalTypeError", err)
	}
	if typeErr.Value != "string" || typeErr.Type != reflect.TypeOf(0) {
		t.Errorf("Parse error = %+v, want string into int", typeErr)
	}
}
