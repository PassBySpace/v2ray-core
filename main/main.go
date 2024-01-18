package main

import (
	core "github.com/v2fly/v2ray-core/v5"
	"github.com/v2fly/v2ray-core/v5/common/cmdarg"
	"github.com/v2fly/v2ray-core/v5/main/commands/base"
	_ "github.com/v2fly/v2ray-core/v5/main/distro/all"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"
)

func main() {
	executeRun()
	//base.RootCommand.Long = "A unified platform for anti-censorship."
	//base.RegisterCommand(commands.CmdRun)
	//base.RegisterCommand(commands.CmdVersion)
	//base.RegisterCommand(commands.CmdTest)
	//base.SortLessFunc = runIsTheFirst
	//base.SortCommands()
	//base.Execute()
}

func runIsTheFirst(i, j *base.Command) bool {
	left := i.Name()
	right := j.Name()
	if left == "run" {
		return true
	}
	if right == "run" {
		return false
	}
	return left < right
}

func executeRun() {
	//server, err := debugV2RayServer()
	server, err := debugV2RayClient()
	if err != nil {
		base.Fatalf("Failed to start: %s", err)
	}

	if err := server.Start(); err != nil {
		base.Fatalf("Failed to start: %s", err)
	}
	defer server.Close()

	// Explicitly triggering GC to remove garbage from config loading.
	runtime.GC()

	{
		osSignals := make(chan os.Signal, 1)
		signal.Notify(osSignals, os.Interrupt, syscall.SIGTERM)
		<-osSignals
	}
}

func fileExists(file string) bool {
	info, err := os.Stat(file)
	return err == nil && !info.IsDir()
}

func debugV2RayServer() (core.Server, error) {
	log.Println("------------ Server Start -------------")
	configFile := "/Users/sunyanfei/ROOT/codes/company/51vv/miaolian/topvpn/configs/json/ss_tls_server.json"
	if !fileExists(configFile) {
		log.Println("load config failed", configFile)
	}
	configFiles := cmdarg.Arg{configFile}
	config, err := core.LoadConfig("json", configFiles)
	if err != nil {
		return nil, newError("failed to read config files: [", configFiles.String(), "]").Base(err)
	}

	server, err := core.New(config)
	if err != nil {
		return nil, newError("failed to create server").Base(err)
	}

	return server, nil
}

func debugV2RayClient() (core.Server, error) {
	log.Println("------------ Client Start -------------")
	configFile := "/Users/sunyanfei/ROOT/codes/company/51vv/miaolian/topvpn/configs/json/ss_tls_client_android.json"
	if !fileExists(configFile) {
		log.Println("load config failed", configFile)
	}
	configFiles := cmdarg.Arg{configFile}
	config, err := core.LoadConfig("json", configFiles)
	if err != nil {
		return nil, newError("failed to read config files: [", configFiles.String(), "]").Base(err)
	}

	server, err := core.New(config)
	if err != nil {
		return nil, newError("failed to create server").Base(err)
	}

	return server, nil
}
