package cmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/majd/hermes/internal/runtimefairplay"
)

func runAuth(ctx context.Context, args []string, output, progress io.Writer) error {
	if len(args) == 0 || args[0] != "login" {
		_, _ = fmt.Fprintln(output, "Usage: hermes auth login [--interface name]")
		if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
			return nil
		}
		return errors.New("unknown auth command")
	}
	interfaceName := "en0"
	set := flag.NewFlagSet("hermes auth login", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.StringVar(&interfaceName, "interface", "en0", "network interface used for FairPlay state")
	set.StringVar(&interfaceName, "i", "en0", "shorthand for --interface")
	if err := set.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(output, "Usage: hermes auth login [--interface name]")
			return nil
		}
		return err
	}
	if set.NArg() != 0 {
		return errors.New("auth login does not accept an IPA path")
	}
	machineID, err := runtimeMachineID(interfaceName)
	if err != nil {
		return err
	}
	defer clear(machineID)
	session, err := loginRuntimeAccount(ctx, progress, machineID)
	if err != nil {
		return err
	}
	defer session.Clear()
	sidb, err := runtimefairplay.Provision(ctx, runtimefairplay.Options{
		Session: session, MachineID: machineID, Progress: progress,
	})
	if err != nil {
		return err
	}
	defer clear(sidb)
	if _, err := runtimefairplay.SaveCachedState(session.DSID(), machineID, sidb); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(output, "authenticated and cached FairPlay state successfully")
	return nil
}
