package api

import (
	"ads-systweak/pkg/execx"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var diagnosticRunner execx.Runner = execx.OSRunner{}

func diagnosticCommand(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return diagnosticRunner.Run(ctx, name, args...)
}

// Preserve the existing array API while making incomplete results visible.
func scanWarnings(w http.ResponseWriter, warnings []string) {
	if len(warnings) == 0 {
		return
	}
	if len(warnings) > 10 {
		warnings = append(warnings[:10], fmt.Sprintf("%d additional scan errors", len(warnings)-10))
	}
	data, _ := json.Marshal(warnings)
	w.Header().Set("X-ADS-Scan-Warnings", string(data))
}
