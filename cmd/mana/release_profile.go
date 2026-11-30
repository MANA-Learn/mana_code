// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"github.com/egoist/mygo"
	"os"
	"path/filepath"
)

// Injected by opt-in prerelease builders. Ordinary and existing release
// builds retain their original state directory and native UI namespace.
var releaseChannel string

func defaultStateDirectory(config, channel string) string {
	profile := "prototype"
	if channel == "alpha" {
		profile = "macos-alpha"
	} else if channel == "beta" {
		profile = "public-beta"
	}
	return filepath.Join(config, "MANA Code", profile)
}

func alphaStoragePaths(state, channel string) map[mygo.PathName]string {
	if channel != "alpha" && channel != "beta" {
		return nil
	}
	return map[mygo.PathName]string{
		mygo.PathUserData: filepath.Join(state, "native-ui"),
		mygo.PathCache:    filepath.Join(state, "native-cache"),
		mygo.PathLogs:     filepath.Join(state, "native-logs"),
	}
}

func prepareAlphaStorage(state, channel string) (map[mygo.PathName]string, error) {
	paths := alphaStoragePaths(state, channel)
	for _, path := range paths {
		// SDK path overrides do not create directories, unlike its defaults.
		// Create only the prerelease-owned subdirectories; never remove an existing
		// file or replace an obstructed path to make startup succeed.
		if err := os.MkdirAll(path, 0700); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func configureReleaseStorage(state string) error {
	if releaseChannel != "alpha" && releaseChannel != "beta" {
		return nil
	}
	absolute, err := filepath.Abs(state)
	if err != nil {
		return err
	}
	paths, err := prepareAlphaStorage(absolute, releaseChannel)
	if err != nil {
		return err
	}
	name := "MANA Code Alpha"
	if releaseChannel == "beta" {
		name = "MANA Code Beta"
	}
	mygo.App.SetName(name)
	for name, path := range paths {
		mygo.App.SetPath(name, path)
	}
	return nil
}

// Keep ordinary development builds compatible while identifying versioned packages.
func releaseWindowTitle() string {
	if releaseVersion == "" {
		return "MANA Code · Prototype 0.42"
	}
	return "MANA Code · " + releaseVersion
}
