//go:build linux || darwin
// +build linux darwin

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
	"time"

	"k8s.io/mount-utils"
	utilexec "k8s.io/utils/exec"
)

func NewSafeMounter(_, _, _ bool, maxConcurrentFormat int, concurrentFormatTimeout time.Duration) (*mount.SafeFormatAndMount, error) {
	opt := mount.WithMaxConcurrentFormat(maxConcurrentFormat, concurrentFormatTimeout)
	return mount.NewSafeFormatAndMount(mount.New(""), utilexec.New(), opt), nil
}

type interfaceWithOpts struct {
	mount.Interface
	disableReadOnlyRemount bool
}

func toInterfaceWithOpts(m *mount.SafeFormatAndMount) interfaceWithOpts {
	if iface, ok := m.Interface.(interfaceWithOpts); ok {
		return iface
	}
	return interfaceWithOpts{Interface: m.Interface}
}

// preReadOnlyRemountHook can run custom logic before remounting for testing purposes.
// It returns a pointer to an error if the remount should be aborted, or nil if it should proceed.
// If read-only remount is disabled, it will return a pointer to a nil error without doing anything else.
func preReadOnlyRemountHook(path string, m *mount.SafeFormatAndMount) *error {
	if iface := toInterfaceWithOpts(m); iface.disableReadOnlyRemount {
		return new(error) // return immediately if read-only remount is disabled
	} else if fake, ok := iface.Interface.(*FakeSafeMounter); ok {
		return fake.preReadOnlyRemountHook(path)
	}
	return nil
}

// postReadOnlyRemountHook runs custom logic (if any) for testing purposes after read-only remount is called.
func postReadOnlyRemountHook(path string, m *mount.SafeFormatAndMount, err error) error {
	if fake, ok := toInterfaceWithOpts(m).Interface.(*FakeSafeMounter); ok {
		return fake.postReadOnlyRemountHook(path, err)
	}
	return err
}

// DisableReadOnlyRemount stops the mounter's file systems from being remounted as read-only before they're unmounted.
func DisableReadOnlyRemount(m *mount.SafeFormatAndMount) {
	iface := toInterfaceWithOpts(m)
	iface.disableReadOnlyRemount = true
	m.Interface = iface
}
