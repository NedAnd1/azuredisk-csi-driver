/*
Copyright 2020 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package mounter

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"k8s.io/mount-utils"
	"k8s.io/utils/exec"
	testingexec "k8s.io/utils/exec/testing"
)

// MountCall records the arguments of a single Mount call.
type MountCall struct {
	Source  string
	Target  string
	FSType  string
	Options []string
}

// FakeSafeMounter implements a mount.Interface interface suitable for use in unit tests.
type FakeSafeMounter struct {
	mount.FakeMounter
	testingexec.FakeExec
}

// NewFakeSafeMounter creates a mount.SafeFormatAndMount instance suitable for use in unit tests.
func NewFakeSafeMounter() (*mount.SafeFormatAndMount, error) {
	if runtime.GOOS == "windows" {
		return NewSafeMounter(true, true, true, 2, time.Duration(120)*time.Second)
	}

	fakeSafeMounter := FakeSafeMounter{}
	fakeSafeMounter.ExactOrder = true

	return &mount.SafeFormatAndMount{
		Interface: &fakeSafeMounter,
		Exec:      &fakeSafeMounter,
	}, nil
}

// Mount overrides mount.FakeMounter.Mount.
func (f *FakeSafeMounter) Mount(source, target, fstype string, options []string) error {
	err := f.FakeMounter.Mount(source, target, fstype, options)

	if strings.Contains(source, "error_mount") {
		return fmt.Errorf("fake Mount: source error")
	} else if strings.Contains(target, "error_mount") {
		return fmt.Errorf("fake Mount: target error")
	}

	return err
}

// MountSensitive overrides mount.FakeMounter.MountSensitive.
func (f *FakeSafeMounter) MountSensitive(source, target, fstype string, opts, sopts []string) error {
	err := f.FakeMounter.MountSensitive(source, target, fstype, opts, sopts)

	if strings.Contains(source, "error_mount_sens") {
		return fmt.Errorf("fake MountSensitive: source error")
	} else if strings.Contains(target, "error_mount_sens") {
		return fmt.Errorf("fake MountSensitive: target error")
	}

	return err
}

// IsLikelyNotMountPoint overrides mount.FakeMounter.IsLikelyNotMountPoint.
func (f *FakeSafeMounter) IsLikelyNotMountPoint(file string) (bool, error) {
	val, err := f.FakeMounter.IsLikelyNotMountPoint(file)

	if strings.Contains(file, "error_is_likely") {
		return false, fmt.Errorf("fake IsLikelyNotMountPoint: fake error")
	}
	if strings.Contains(file, "false_is_likely") {
		return false, nil
	}

	return val, err
}

// IsMountPoint overrides mount.FakeMounter.IsMountPoint.
func (f *FakeSafeMounter) IsMountPoint(file string) (bool, error) {
	notMnt, err := f.IsLikelyNotMountPoint(file)
	if err != nil {
		return false, err
	}
	return !notMnt, nil
}

// SetNextCommandOutputScripts sets the output scripts for the next sequence of command invocations.
func (f *FakeSafeMounter) SetNextCommandOutputScripts(scripts ...testingexec.FakeAction) {
	for _, script := range scripts {
		outputScripts := []testingexec.FakeAction{script}
		fakeCmdAction := func(cmd string, args ...string) exec.Cmd {
			fakeCmd := &testingexec.FakeCmd{}
			fakeCmd.OutputScript = outputScripts
			fakeCmd.CombinedOutputScript = outputScripts
			fakeCmd.OutputCalls = 0

			return testingexec.InitFakeCmd(fakeCmd, cmd, args...)
		}

		f.CommandScript = append(f.CommandScript, fakeCmdAction)
	}
}

func (f *FakeSafeMounter) GetMountOptions(logIndex int) ([]string, bool) {
	log := f.GetLog()
	if logIndex < 0 || logIndex >= len(log) {
		return []string{}, false
	}
	src := log[logIndex].Source
	tgt := log[logIndex].Target
	mps, _ := f.List()
	for _, mp := range mps {
		if mp.Device == src && mp.Path == tgt {
			return mp.Opts, true
		}
	}
	return []string{}, false
}

func (f *FakeSafeMounter) preReadOnlyRemountHook(path string) *error {
	return nil
}

func (f *FakeSafeMounter) postReadOnlyRemountHook(path string, err error) error {
	if errors.Is(err, os.ErrPermission) {
		if _, err := os.Lstat(path); err == nil {
			// If the path exists, remount-readonly can fail in unit tests due to lack of privileges.
			return nil
		}
	}
	return err
}
