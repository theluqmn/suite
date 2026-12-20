// service to get system resources
package services

import (
	"runtime"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/disk"
)

// get percentage of processor usage
func ResourcesProcessorUsage() float64 {
	processorPercentage, err := cpu.Percent(0, false)
	if err != nil || len(processorPercentage) == 0 {
		return 0
	}

	return processorPercentage[0]
}

// get memory usage in B. returns total memory and used memory.
func ResourcesMemoryUsage() (int, int) {
	memory, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0
	}

	return int(memory.Total), int(memory.Used)
}

// get disk usage in B. returns total disk space and used
func ResourceDiskUsage() (int, int) {
	var path string
	
	if runtime.GOOS == "windows" {
		path = `C:\`
	} else {
		path = "/"
	}

	disk, err := disk.Usage(path)
	if err != nil {
		return 0, 0
	}

	return int(disk.Total), int(disk.Used)
}