package cmd

import (
	"fmt"
	"os"
	"path/filepath"
)

type memoryLimits struct {
	min     string
	max     string
	high    string
	swapMax string
}

func newMemoryLimits(min string, max string, high string, swapMax string) memoryLimits {
	return memoryLimits{
		min:     min,
		max:     max,
		high:    high,
		swapMax: swapMax,
	}
}

func (cgroup cgroup) setMinimumMemoryInCgroup() error {
	memoryLimitPath := filepath.Join(cgroup.cgroupDirectory, "memory.min")
	if err := os.WriteFile(memoryLimitPath, []byte(cgroup.memory.min), 0644); err != nil {
		return fmt.Errorf("failed to set minimum memory for cgroup %s", cgroup.id)
	}
	return nil
}

func (cgroup cgroup) setMaximumMemoryInCgroup() error {
	memoryLimitPath := filepath.Join(cgroup.cgroupDirectory, "memory.max")
	if err := os.WriteFile(memoryLimitPath, []byte(cgroup.memory.max), 0644); err != nil {
		return fmt.Errorf("failed to set maximum memory for cgroup %s", cgroup.id)
	}
	return nil
}

func (cgroup cgroup) setMaximumSwapMemoryInCgroup() error {
	memoryLimitPath := filepath.Join(cgroup.cgroupDirectory, "memory.swap.max")
	if err := os.WriteFile(memoryLimitPath, []byte(cgroup.memory.swapMax), 0644); err != nil {
		return fmt.Errorf("failed to set maximum swap memory for cgroup %s", cgroup.id)
	}
	return nil
}

func (cgroup cgroup) setHighMemoryInCgroup() error {
	memoryLimitPath := filepath.Join(cgroup.cgroupDirectory, "memory.high")
	if err := os.WriteFile(memoryLimitPath, []byte(cgroup.memory.high), 0644); err != nil {
		return fmt.Errorf("failed to set high memory for cgroup %s", cgroup.id)
	}
	return nil
}
