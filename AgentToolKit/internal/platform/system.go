package platform

import (
	"os"
	"runtime"
	"time"
)

type SystemInfo struct {
	ObservedAt           time.Time `json:"observed_at"`
	Hostname             string    `json:"hostname"`
	OS                   string    `json:"os"`
	Architecture         string    `json:"architecture"`
	LogicalCPUsAvailable int       `json:"logical_cpus_available"`
	GoVersion            string    `json:"go_version"`
	PID                  int       `json:"pid"`
}

func CollectSystem() (SystemInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return SystemInfo{}, err
	}

	return SystemInfo{
		ObservedAt:           time.Now().UTC(),
		Hostname:             hostname,
		OS:                   runtime.GOOS,
		Architecture:         runtime.GOARCH,
		LogicalCPUsAvailable: runtime.NumCPU(),
		GoVersion:            runtime.Version(),
		PID:                  os.Getpid(),
	}, nil
}
