package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

type SysInfo struct {
	CPU       float64
	MemUsed   float64
	MemTotal  float64
	MemPerc   float64
	DiskUsed  float64
	DiskTotal float64
	DiskPerc  float64
}

func main() {
	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Запускаем мониторинг в отдельной горутине
	go func() {
		for {
			info := collectMetrics()
			printMetrics(info)
			time.Sleep(2 * time.Second)
		}
	}()

	// Ждём сигнала завершения
	<-sigChan
	fmt.Println("\nВыход из программы...")
}

func collectMetrics() SysInfo {
	var info SysInfo

	// CPU
	cpuPerc, err := cpu.Percent(time.Second, false)
	if err == nil && len(cpuPerc) > 0 {
		info.CPU = cpuPerc[0]
	}

	// Memory
	memStat, err := mem.VirtualMemory()
	if err == nil {
		info.MemTotal = float64(memStat.Total) / (1024 * 1024 * 1024)
		info.MemUsed = float64(memStat.Used) / (1024 * 1024 * 1024)
		info.MemPerc = memStat.UsedPercent
	}

	// Disk — определяем корневой путь в зависимости от ОС
	diskPath := "/"
	if os.PathSeparator == '\\' {
		diskPath = "C:"
	}
	diskStat, err := disk.Usage(diskPath)
	if err == nil {
		info.DiskTotal = float64(diskStat.Total) / (1024 * 1024 * 1024)
		info.DiskUsed = float64(diskStat.Used) / (1024 * 1024 * 1024)
		info.DiskPerc = diskStat.UsedPercent
	}

	return info
}

func printMetrics(info SysInfo) {
	// Используем \r для перезаписи строки (чтобы не плодить тысячи строк)
	fmt.Printf("\rCPU: %6.2f%% | MEM: %6.2f%% (%.2f/%.2f GB) | DISK: %6.2f%% (%.2f/%.2f GB)",
		info.CPU,
		info.MemPerc,
		info.MemUsed,
		info.MemTotal,
		info.DiskPerc,
		info.DiskUsed,
		info.DiskTotal,
	)
}
