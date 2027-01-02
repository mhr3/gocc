// Copyright 2023 Roman Atachiants
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildTags(t *testing.T) {
	for name, tags := range map[string]string{
		"arm64": "arm64", "neon": "arm64", "sve": "arm64", "sve2": "arm64",
		"amd64": "amd64", "avx2": "amd64", "avx512": "amd64",
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := For(name)
			if assert.NoError(t, err) {
				assert.Equal(t, "//go:build !noasm && "+tags, cfg.BuildTags)
			}
		})
	}
}

// An architecture never stands for an operating system: --with-os-tag adds
// that to the build tags of any of them.
func TestNoArchitectureForDarwin(t *testing.T) {
	_, err := For("apple")
	assert.ErrorContains(t, err, "unsupported architecture: apple")
}
