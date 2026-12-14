package config

import "strings"

type Storage struct {
	Driver            string
	SupabaseURL       string
	SupabaseSecretKey string
	SupabaseBucket    string
}

func LoadStorageConfig() Storage {
	return Storage{
		Driver:            strings.ToLower(strings.TrimSpace(getEnv("STORAGE_DRIVER", "local"))),
		SupabaseURL:       strings.TrimRight(strings.TrimSpace(getEnv("SUPABASE_URL", "")), "/"),
		SupabaseSecretKey: strings.TrimSpace(getEnv("SUPABASE_SERVICE_KEY", "")),
		SupabaseBucket:    strings.Trim(strings.TrimSpace(getEnv("SUPABASE_BUCKET", "lingualoop-uploads")), "/"),
	}
}
