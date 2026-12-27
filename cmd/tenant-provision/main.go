package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"creator-subdomains/internal/infrai"
)

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	baseURL := os.Getenv("INFRAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.infrai.cc"
	}
	bucket := os.Getenv("ASSET_BUCKET")
	hostname := os.Getenv("TENANT_HOSTNAME")
	target := os.Getenv("TENANT_TARGET")
	if err := validateEnvironment(key, bucket, hostname, target); err != nil {
		log.Fatal(err)
	}

	client := infrai.NewClient(baseURL, key, http.DefaultClient)
	result, err := client.ProvisionTenant(context.Background(), infrai.Tenant{
		Slug:        "studio-aurora",
		Hostname:    hostname,
		Target:      target,
		AssetKey:    "releases/welcome.zip",
		AssetBucket: bucket,
	})
	if err != nil {
		log.Fatal(err)
	}

	encoded, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(encoded))
}

func validateEnvironment(key, bucket, hostname, target string) error {
	missing := make([]string, 0, 4)
	for name, value := range map[string]string{
		"INFRAI_API_KEY":  key,
		"ASSET_BUCKET":    bucket,
		"TENANT_HOSTNAME": hostname,
		"TENANT_TARGET":   target,
	} {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing environment configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}
