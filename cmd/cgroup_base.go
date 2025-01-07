package cmd

import (
	"fmt"
	"github.com/google/uuid"
	"log"
	"os"
	"path/filepath"
)

type limits struct {
	cpu    int
	memory memoryLimits
}

type cgroup struct {
	processIDs      int
	baseDirectory   string
	cgroupDirectory string
	id              string
	limits
}

var containerCgroup = cgroup{}

func cgroupSetup() (cgroup, error) {
	basePath := "/sys/fs/cgroup"
	containerID := uuid.New().String()

	cgroupDir := filepath.Join(basePath, containerID)

	memoryLimits := newMemoryLimits("11M", "13M", "12M", "0M")

	containerCgroup = cgroup{
		baseDirectory:   basePath,
		cgroupDirectory: cgroupDir,
		id:              containerID,
		limits: limits{
			cpu:    1000,
			memory: memoryLimits,
		},
	}

	err := containerCgroup.createDirectory()
	if err != nil {
		return containerCgroup, err
	}

	err = containerCgroup.setMinimumMemoryInCgroup()
	if err != nil {
		return containerCgroup, err
	}

	err = containerCgroup.setMaximumMemoryInCgroup()
	if err != nil {
		return containerCgroup, err
	}

	err = containerCgroup.setHighMemoryInCgroup()
	if err != nil {
		return containerCgroup, err
	}

	err = containerCgroup.setMaximumSwapMemoryInCgroup()
	if err != nil {
		return containerCgroup, err
	}

	log.Println(containerCgroup)

	return containerCgroup, nil
}

func (cgroup cgroup) createDirectory() error {
	err := os.MkdirAll(cgroup.cgroupDirectory, 0755)
	if err != nil {
		return fmt.Errorf("failed to create cgroup unified directory %s", cgroup.id)
	}
	return nil
}

func (cgroup cgroup) linkProcessIDs() error {
	cgroupProcsFile := fmt.Sprintf("/sys/fs/cgroup/%s/cgroup.procs", cgroup.id)
	if err := os.WriteFile(cgroupProcsFile, []byte(fmt.Sprintf("%d", cgroup.processIDs)), 0644); err != nil {
		log.Fatal("Failed to write PID to cgroup.procs: ", err)
	}

	return nil
}

func (cgroup cgroup) addProcessIDToCgroup(pid int) error {
	cgroupProcsFile := fmt.Sprintf("/sys/fs/cgroup/%s/cgroup.procs", cgroup.id)
	if err := os.WriteFile(cgroupProcsFile, []byte(fmt.Sprintf("%d", cgroup.processIDs)), 0644); err != nil {
		log.Fatal("Failed to write PID to cgroup.procs: ", err)
	}

	return nil
}
