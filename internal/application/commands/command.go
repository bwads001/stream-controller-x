package commands

import (
	"context"
	"fmt"

	"github.com/bryan/stream-controller-x/internal/domain/primitives"
)

// Command represents a business action that can be executed
type Command interface {
	Execute(ctx context.Context) error
	Description() string
	CanUndo() bool
}

// UndoableCommand represents a command that can be undone
type UndoableCommand interface {
	Command
	Undo(ctx context.Context) error
}

// CommandResult represents the result of command execution
type CommandResult struct {
	Success bool
	Message string
	Error   error
	Data    interface{}
}

// CommandExecutor handles command execution with proper error handling and logging
type CommandExecutor struct {
	eventBus primitives.EventBus
}

// NewCommandExecutor creates a new command executor
func NewCommandExecutor(eventBus primitives.EventBus) *CommandExecutor {
	return &CommandExecutor{
		eventBus: eventBus,
	}
}

// Execute runs a command and publishes appropriate events
func (e *CommandExecutor) Execute(ctx context.Context, cmd Command) CommandResult {
	// Publish command started event
	if e.eventBus != nil {
		e.eventBus.Publish(primitives.NewBaseEvent("command.started", cmd.Description()))
	}

	// Execute the command
	err := cmd.Execute(ctx)

	result := CommandResult{
		Success: err == nil,
		Message: cmd.Description(),
		Error:   err,
	}

	// Publish result event
	if e.eventBus != nil {
		if err != nil {
			e.eventBus.Publish(primitives.NewBaseEvent("command.failed", cmd.Description()))
		} else {
			e.eventBus.Publish(primitives.NewBaseEvent("command.succeeded", cmd.Description()))
		}
	}

	return result
}

// =============================================================================
// COMMAND EVENTS
// =============================================================================

// CommandStartedEvent published when a command begins execution
type CommandStartedEvent struct {
	Description string
}

// CommandSucceededEvent published when a command succeeds
type CommandSucceededEvent struct {
	Description string
	Data        interface{}
}

// CommandFailedEvent published when a command fails
type CommandFailedEvent struct {
	Description string
	Error       error
}

// =============================================================================
// BASE COMMAND IMPLEMENTATION
// =============================================================================

// BaseCommand provides common functionality for commands
type BaseCommand struct {
	description string
	undoable    bool
}

// NewBaseCommand creates a new base command
func NewBaseCommand(description string, undoable bool) BaseCommand {
	return BaseCommand{
		description: description,
		undoable:    undoable,
	}
}

// Description returns the command description
func (c BaseCommand) Description() string {
	return c.description
}

// CanUndo returns whether the command can be undone
func (c BaseCommand) CanUndo() bool {
	return c.undoable
}

// =============================================================================
// VALIDATION COMMAND
// =============================================================================

// ValidationCommand wraps another command with validation
type ValidationCommand struct {
	BaseCommand
	wrapped   Command
	validator func() error
}

// NewValidationCommand creates a command with validation
func NewValidationCommand(wrapped Command, validator func() error) *ValidationCommand {
	return &ValidationCommand{
		BaseCommand: NewBaseCommand(wrapped.Description(), wrapped.CanUndo()),
		wrapped:     wrapped,
		validator:   validator,
	}
}

// Execute runs validation then executes the wrapped command
func (c *ValidationCommand) Execute(ctx context.Context) error {
	// Run validation first
	if c.validator != nil {
		if err := c.validator(); err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}
	}

	// Execute the wrapped command
	return c.wrapped.Execute(ctx)
}

// Undo undoes the wrapped command if it supports undo
func (c *ValidationCommand) Undo(ctx context.Context) error {
	if undoable, ok := c.wrapped.(UndoableCommand); ok {
		return undoable.Undo(ctx)
	}
	return fmt.Errorf("command does not support undo")
}