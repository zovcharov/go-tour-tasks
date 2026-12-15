package task3

import "testing"

func TestCheckResponse(t *testing.T) {
	if err := CheckResponse("http://x.com", 200); err != nil {
		t.Errorf("200: %v", err)
	}
	if err := CheckResponse("http://x.com", 204); err != nil {
		t.Errorf("204: %v", err)
	}
	err := CheckResponse("http://x.com/api", 404)
	if err == nil {
		t.Fatal("404 без ошибки")
	}
	if err.Error() != "GET http://x.com/api failed with status 404" {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestErrorHelpers(t *testing.T) {
	clientErr := CheckResponse("http://x.com", 404)
	if !IsClientError(clientErr) {
		t.Error("IsClientError(404) = false")
	}
	if IsServerError(clientErr) {
		t.Error("IsServerError(404) = true")
	}
	if StatusOf(clientErr) != 404 {
		t.Errorf("StatusOf = %d", StatusOf(clientErr))
	}

	serverErr := CheckResponse("http://x.com", 503)
	if !IsServerError(serverErr) {
		t.Error("IsServerError(503) = false")
	}
	if IsClientError(serverErr) {
		t.Error("IsClientError(503) = true")
	}
	if StatusOf(serverErr) != 503 {
		t.Errorf("StatusOf = %d", StatusOf(serverErr))
	}

	if IsClientError(nil) || IsServerError(nil) || StatusOf(nil) != 0 {
		t.Error("хелперы на nil")
	}
	// ошибка другого типа
	other := &testError{}
	if StatusOf(other) != 0 {
		t.Error("StatusOf(другая ошибка) != 0")
	}
}

type testError struct{}

func (e *testError) Error() string { return "test" }
