package task5

import "testing"

func TestIsHelpers(t *testing.T) {
	if !IsTemporary(&TempError{"x"}) {
		t.Error("IsTemporary(TempError) = false")
	}
	if IsTemporary(&FatalError{"x"}) {
		t.Error("IsTemporary(FatalError) = true")
	}
	if !IsFatal(&FatalError{"x"}) {
		t.Error("IsFatal(FatalError) = false")
	}
	if IsFatal(&TempError{"x"}) {
		t.Error("IsFatal(TempError) = true")
	}
	if IsTemporary(nil) || IsFatal(nil) {
		t.Error("Is*(nil) = true")
	}
	if (&TempError{"db"}).Error() != "temporary: db" {
		t.Errorf("TempError.Error = %q", (&TempError{"db"}).Error())
	}
	if (&FatalError{"disk"}).Error() != "fatal: disk" {
		t.Errorf("FatalError.Error = %q", (&FatalError{"disk"}).Error())
	}
}

func TestRetrySuccess(t *testing.T) {
	calls := 0
	err := Retry(func() error {
		calls++
		return nil
	}, 3)
	if err != nil || calls != 1 {
		t.Errorf("Retry(успех) = %v, вызовов %d", err, calls)
	}
}

func TestRetryEventuallySucceeds(t *testing.T) {
	calls := 0
	err := Retry(func() error {
		calls++
		if calls < 3 {
			return &TempError{"not ready"}
		}
		return nil
	}, 5)
	if err != nil {
		t.Errorf("Retry = %v", err)
	}
	if calls != 3 {
		t.Errorf("вызовов %d, want 3", calls)
	}
}

func TestRetryExhaustsAttempts(t *testing.T) {
	calls := 0
	err := Retry(func() error {
		calls++
		return &TempError{"always"}
	}, 3)
	if err == nil {
		t.Error("Retry без ошибки после исчерпания попыток")
	}
	if calls != 3 {
		t.Errorf("вызовов %d, want 3", calls)
	}
	if !IsTemporary(err) {
		t.Error("вернулась не временная ошибка")
	}
}

func TestRetryFatalStopsImmediately(t *testing.T) {
	calls := 0
	err := Retry(func() error {
		calls++
		return &FatalError{"boom"}
	}, 5)
	if err == nil || !IsFatal(err) {
		t.Errorf("Retry(fatal) = %v", err)
	}
	if calls != 1 {
		t.Errorf("фатальная ошибка повторялась: %d вызовов", calls)
	}
}

func TestRetryUnknownError(t *testing.T) {
	calls := 0
	err := Retry(func() error {
		calls++
		return &testErr{}
	}, 5)
	if err == nil {
		t.Error("Retry(unknown) без ошибки")
	}
	if calls != 1 {
		t.Errorf("неизвестная ошибка повторялась: %d вызовов", calls)
	}
}

type testErr struct{}

func (e *testErr) Error() string { return "unknown" }
