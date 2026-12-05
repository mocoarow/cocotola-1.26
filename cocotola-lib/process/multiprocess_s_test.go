package process_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/process"
)

func Test_Run_shouldReturnZero_whenAllProcessesSucceed(t *testing.T) {
	t.Parallel()

	// given
	successFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			return nil
		}
	}

	// when
	code := process.Run(context.Background(), successFunc, successFunc)

	// then
	require.Equal(t, 0, code, "expected exit code 0")
}

func Test_Run_shouldReturnZero_whenProcessReturnsCanceled(t *testing.T) {
	t.Parallel()

	// given
	cancelFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			return context.Canceled
		}
	}

	// when
	code := process.Run(context.Background(), cancelFunc)

	// then
	require.Equal(t, 0, code, "expected exit code 0")
}

func Test_Run_shouldReturnZero_whenProcessReturnsGracefulShutdown(t *testing.T) {
	t.Parallel()

	// given
	shutdownFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			return fmt.Errorf("signal received: %w", process.ErrGracefulShutdown)
		}
	}

	// when
	code := process.Run(context.Background(), shutdownFunc)

	// then
	require.Equal(t, 0, code, "expected exit code 0")
}

func Test_Run_shouldReturnZero_whenGracefulShutdownCancelsOtherProcesses(t *testing.T) {
	t.Parallel()

	// given
	shutdownFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			return fmt.Errorf("signal received: %w", process.ErrGracefulShutdown)
		}
	}
	waitCancelFunc := func(ctx context.Context) process.RunProcess {
		return func() error {
			<-ctx.Done()
			return fmt.Errorf("server stopped: %w", ctx.Err())
		}
	}

	// when
	code := process.Run(context.Background(), waitCancelFunc, shutdownFunc)

	// then
	require.Equal(t, 0, code, "expected exit code 0")
}

func Test_Run_shouldReturnOne_whenProcessReturnsError(t *testing.T) {
	t.Parallel()

	// given
	errFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			return errors.New("something went wrong")
		}
	}

	// when
	code := process.Run(context.Background(), errFunc)

	// then
	require.Equal(t, 1, code, "expected exit code 1")
}

func Test_Run_shouldReturnOne_whenCanceledAndRealErrorAreMixed(t *testing.T) {
	t.Parallel()

	// given: synchronize both goroutines to trigger the race
	startCh := make(chan struct{})
	var readyWg sync.WaitGroup
	readyWg.Add(2)

	go func() {
		readyWg.Wait()
		close(startCh)
	}()

	cancelFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			readyWg.Done()
			<-startCh
			return context.Canceled
		}
	}
	errFunc := func(_ context.Context) process.RunProcess {
		return func() error {
			readyWg.Done()
			<-startCh
			return errors.New("real error")
		}
	}

	// when
	code := process.Run(context.Background(), cancelFunc, errFunc)

	// then
	require.Equal(t, 1, code, "expected exit code 1")
}

func Test_Run_shouldReturnOne_whenMultipleGoroutinesReturnErrorsConcurrently(t *testing.T) {
	t.Parallel()

	// given: start all three goroutines simultaneously to stress nonShutdownErr locking
	const numFuncs = 3
	startCh := make(chan struct{})
	var readyWg sync.WaitGroup
	readyWg.Add(numFuncs)

	go func() {
		readyWg.Wait()
		close(startCh)
	}()

	makeErrFunc := func(msg string) process.RunProcessFunc {
		return func(_ context.Context) process.RunProcess {
			return func() error {
				readyWg.Done()
				<-startCh
				return errors.New(msg)
			}
		}
	}

	// when
	code := process.Run(context.Background(),
		makeErrFunc("error1"),
		makeErrFunc("error2"),
		makeErrFunc("error3"),
	)

	// then
	require.Equal(t, 1, code, "expected exit code 1")
}
