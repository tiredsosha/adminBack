package protocols

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/tiredsosha/admin/tools/logger"
	"github.com/tiredsosha/gopjlink"
)

// func SendPjlink(ip, command string) {
// 	defer func() {
// 		if r := recover(); r != nil {
// 			// Log the panic or handle it as needed
// 			logger.Error.Printf("Recovered from panic in GetPjlink: %v", r)
// 		}
// 	}()

// 	proj := pjlink.NewProjector(ip, "")
// 	// fmt.Println(ip, command)

// 	switch command {
// 	case "on":
// 		if err := proj.TurnOn(); err != nil {
// 			logger.Error.Printf("couldn't send execute pjlink %v", err)
// 		}
// 	case "off":
// 		if err := proj.TurnOff(); err != nil {
// 			logger.Error.Printf("couldn't send execute pjlink %v", err)
// 		}
// 	}

// }

func SendPjlink(ip, command string) {
	var boolCommand bool

	if command == "on" {
		boolCommand = true
	} else {
		boolCommand = false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Initialize your projector object with connection details
	proj := gopjlink.NewProjector(ip) // or however the constructor is defined

	// Send power off command
	err := proj.SetPower(ctx, boolCommand)
	if err != nil {
		logger.Error.Printf("couldn't send execute pjlink %v", err)
	}
}

// func GetPjlink(ip string) int {
// 	response := 520
// 	proj := pjlink.NewProjector(ip, "")
// 	status, err := proj.GetPowerStatus()
// 	if err != nil {
// 		logger.Error.Printf("couldn't send execute pjlink %v", err)
// 	} else {
// 		if len(status.Response) > 0 {
// 			//logger.Info.Println("pjlink status -", status.Response)
// 			boolStatus, _ := strconv.ParseBool(status.Response[0])
// 			if boolStatus {
// 				response = 200
// 			} else {
// 				response = 521
// 			}
// 		}
// 	}
// 	logger.Info.Println("pjlink status -", response)
// 	return response
// }

func GetProjectorStatus(ip string) int {
	address := net.ParseIP(ip)
	if address == nil || address.To4() == nil {
		logger.Error.Printf("invalid projector IPv4 address %q", ip)
		return 520
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ping.exe", "-4", "-n", "1", "-w", "1000", address.String())
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		logger.Error.Printf("ping command for projector %s timed out: %v", ip, ctx.Err())
		return 520
	}
	if err == nil {
		if !hasPingReply(output) {
			return 521
		}
		return 200
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return 521
	}
	logger.Error.Printf("failed to run ping for projector %s: %v", ip, err)
	return 520
}

func hasPingReply(output []byte) bool {
	return strings.Contains(strings.ToUpper(string(output)), "TTL=")
}
