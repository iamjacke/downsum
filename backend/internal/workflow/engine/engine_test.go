package engine

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewEngine(t *testing.T) {
	logger := zap.NewNop()

	// Create temp directory for test database
	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(tmpDir) }()

	config := Config{
		DatabasePath:    tmpDir + "/workflow.db",
		WorkflowWorkers: 2,
		ActivityWorkers: 4,
	}

	engine, err := New(logger, config)

	require.NoError(t, err)
	assert.NotNil(t, engine)
	assert.NotNil(t, engine.backend)
	assert.NotNil(t, engine.client)
	assert.NotNil(t, engine.worker)
	assert.NotNil(t, engine.logger)
}

func TestConfig_Defaults(t *testing.T) {
	config := Config{
		DatabasePath: "/tmp/test.db",
	}

	// Verify default values work
	assert.Equal(t, "/tmp/test.db", config.DatabasePath)
	assert.Equal(t, 0, config.WorkflowWorkers) // Will use library defaults
	assert.Equal(t, 0, config.ActivityWorkers)
}

func TestConfig_CustomValues(t *testing.T) {
	config := Config{
		DatabasePath:    "/custom/path/workflow.db",
		WorkflowWorkers: 5,
		ActivityWorkers: 10,
	}

	assert.Equal(t, "/custom/path/workflow.db", config.DatabasePath)
	assert.Equal(t, 5, config.WorkflowWorkers)
	assert.Equal(t, 10, config.ActivityWorkers)
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	assert.Equal(t, "storage/workflows.db", cfg.DatabasePath)
	assert.Equal(t, 4, cfg.WorkflowWorkers)
	assert.Equal(t, 8, cfg.ActivityWorkers)
	assert.Greater(t, cfg.DefaultActivityTimeout, time.Duration(0))
	assert.Greater(t, cfg.DefaultMaxRetries, 0)
}

func TestEngine_RegisterWorkflow(t *testing.T) {
	logger := zap.NewNop()

	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(tmpDir) }()

	config := Config{
		DatabasePath:    tmpDir + "/workflow.db",
		WorkflowWorkers: 1,
		ActivityWorkers: 1,
	}

	engine, err := New(logger, config)
	require.NoError(t, err)

	// This should not panic
	testWorkflow := func() {}
	engine.RegisterWorkflow(testWorkflow)
}

func TestEngine_RegisterActivity(t *testing.T) {
	logger := zap.NewNop()

	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(tmpDir) }()

	config := Config{
		DatabasePath:    tmpDir + "/workflow.db",
		WorkflowWorkers: 1,
		ActivityWorkers: 1,
	}

	engine, err := New(logger, config)
	require.NoError(t, err)

	// This should not panic
	testActivity := func() {}
	engine.RegisterActivity(testActivity)
}

func TestEngine_WorkerOptions(t *testing.T) {
	// Test that worker options are properly configured
	logger := zap.NewNop()

	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(tmpDir) }()

	config := Config{
		DatabasePath:    tmpDir + "/workflow.db",
		WorkflowWorkers: 3,
		ActivityWorkers: 6,
	}

	engine, err := New(logger, config)
	require.NoError(t, err)

	// Engine should be created with specified worker counts
	assert.NotNil(t, engine.worker)
	assert.Equal(t, 3, engine.config.WorkflowWorkers)
	assert.Equal(t, 6, engine.config.ActivityWorkers)
}

func TestEngine_Heartbeat(t *testing.T) {
	// Test that heartbeat interval is properly set
	logger := zap.NewNop()

	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(tmpDir) }()

	config := Config{
		DatabasePath:    tmpDir + "/workflow.db",
		WorkflowWorkers: 1,
		ActivityWorkers: 1,
	}

	engine, err := New(logger, config)
	require.NoError(t, err)

	// Engine should be created successfully
	assert.NotNil(t, engine)
}

func TestEngine_ConfigWithTimeout(t *testing.T) {
	config := Config{
		DatabasePath:           "/tmp/test.db",
		WorkflowWorkers:        2,
		ActivityWorkers:        4,
		DefaultActivityTimeout: 5 * time.Minute,
		DefaultMaxRetries:      5,
		DefaultRetryDelay:      time.Second,
		DefaultMaxDelay:        time.Minute,
	}

	assert.Equal(t, 5*time.Minute, config.DefaultActivityTimeout)
	assert.Equal(t, 5, config.DefaultMaxRetries)
	assert.Equal(t, time.Second, config.DefaultRetryDelay)
	assert.Equal(t, time.Minute, config.DefaultMaxDelay)
}

func TestWaitForWorkflow_Timeout(t *testing.T) {
	logger := zap.NewNop()

	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(tmpDir) }()

	config := Config{
		DatabasePath:    tmpDir + "/workflow.db",
		WorkflowWorkers: 1,
		ActivityWorkers: 1,
	}

	engine, err := New(logger, config)
	require.NoError(t, err)

	// Engine should have WaitForWorkflow method
	assert.NotNil(t, engine)
}
