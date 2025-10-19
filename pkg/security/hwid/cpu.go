package hwid

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/cpu"
)

func GetCPUName() string {
	info, err := cpu.Info()
	if err != nil || len(info) == 0 {
		return ""
	}
	return info[0].ModelName
}
func GetCPUCores() (int, error) {
	count, err := cpu.Counts(false) // false = physical cores
	if err != nil {
		return 0, fmt.Errorf("failed to count CPU cores: %w", err)
	}
	return count, nil
}
