package main

import (
	"testing"
)

func baseEnv() map[string]string {
	return map[string]string{
		"CENTRIFUGO_API_URLS":        "http://cf-1:8000/api, http://cf-2:8000/api",
		"CENTRIFUGO_API_KEY":         "api-key",
		"CENTRIFUGO_HMAC_SECRET":     "conn-secret",
		"CENTRIFUGO_SUB_HMAC_SECRET": "sub-secret",
		"GATEWAY_APPS_FILE":          "/etc/gateway/apps.yml",
	}
}

func mapGetenv(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadConfigValidDefaultsAndSentinel(t *testing.T) {
	env := baseEnv()
	env["REDIS_SENTINEL_ADDRS"] = "s1:26379, s2:26379"
	env["REDIS_SENTINEL_MASTER"] = "quizbattle"
	env["REDIS_PASSWORD"] = "pw"

	cfg, err := loadConfig(mapGetenv(env))
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if len(cfg.centrifugoURLs) != 2 || cfg.centrifugoURLs[0] != "http://cf-1:8000/api" || cfg.centrifugoURLs[1] != "http://cf-2:8000/api" {
		t.Fatalf("centrifugoURLs = %v", cfg.centrifugoURLs)
	}
	if cfg.grpcAddr != defaultGRPCAddr || cfg.httpAddr != defaultHTTPAddr {
		t.Fatalf("addrs = (%q, %q), want defaults", cfg.grpcAddr, cfg.httpAddr)
	}
	if len(cfg.redisSentinelAddrs) != 2 || cfg.redisSentinelMaster != "quizbattle" || cfg.redisPassword != "pw" {
		t.Fatalf("redis sentinel cfg = %+v", cfg)
	}
}

func TestLoadConfigValidationErrors(t *testing.T) {
	for _, missing := range []string{
		"CENTRIFUGO_API_URLS",
		"CENTRIFUGO_API_KEY",
		"CENTRIFUGO_HMAC_SECRET",
		"CENTRIFUGO_SUB_HMAC_SECRET",
		"GATEWAY_APPS_FILE",
	} {
		t.Run("missing_"+missing, func(t *testing.T) {
			env := baseEnv()
			delete(env, missing)
			if _, err := loadConfig(mapGetenv(env)); err == nil {
				t.Fatalf("expected error when %s is missing", missing)
			}
		})
	}

	t.Run("sentinel_without_master", func(t *testing.T) {
		env := baseEnv()
		env["REDIS_SENTINEL_ADDRS"] = "s1:26379"
		if _, err := loadConfig(mapGetenv(env)); err == nil {
			t.Fatal("expected error when REDIS_SENTINEL_MASTER is missing")
		}
	})
}
