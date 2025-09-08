package config

import (
	"testing"

	"github.com/eryph-org/go-client/runtime/environment"
)

// Debug test to see what paths GetStore actually computes
func TestDebugStorePaths(t *testing.T) {
	env := environment.NewTestEnvironment()
	env.SetPlatform("linux") // Test with Linux first
	
	// Create stores and see what paths they compute
	currentDirStore := GetStore(CurrentDirectory, env, "test")
	userHomeStore := GetStore(UserHome, env, "test")
	systemStore := GetStore(System, env, "test")
	
	t.Logf("CurrentDirectory store path: %s", currentDirStore.StorePath())
	t.Logf("UserHome store path: %s", userHomeStore.StorePath())
	t.Logf("System store path: %s", systemStore.StorePath())
	
	// Also check what the TestEnvironment thinks the paths should be
	currentDirPath, _ := env.GetConfigPath(environment.CurrentDirectory)
	userHomePath, _ := env.GetConfigPath(environment.UserHome)
	systemPath, _ := env.GetConfigPath(environment.System)
	
	t.Logf("TestEnv CurrentDirectory path: %s", currentDirPath)
	t.Logf("TestEnv UserHome path: %s", userHomePath)
	t.Logf("TestEnv System path: %s", systemPath)
}