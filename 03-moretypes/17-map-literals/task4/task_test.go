package task4

import "testing"

func TestDefaultEnv(t *testing.T) {
	envs := DefaultEnv()
	if len(envs) != 3 {
		t.Fatalf("len = %d, want 3", len(envs))
	}
	dev := envs["dev"]
	if dev.Host != "localhost" || dev.Port != 8080 || !dev.Debug {
		t.Errorf("dev = %+v", dev)
	}
	prod := envs["prod"]
	if prod.Host != "example.com" || prod.Port != 443 || prod.Debug {
		t.Errorf("prod = %+v", prod)
	}
	staging := envs["staging"]
	if staging.Host != "staging.example.com" || staging.Port != 8443 || staging.Debug {
		t.Errorf("staging = %+v", staging)
	}
}

func TestGetEnv(t *testing.T) {
	env, ok := GetEnv("prod")
	if !ok || env.Port != 443 {
		t.Errorf("GetEnv(prod) = (%+v, %v)", env, ok)
	}
	if _, ok := GetEnv("unknown"); ok {
		t.Error("GetEnv(unknown) = true")
	}
}
