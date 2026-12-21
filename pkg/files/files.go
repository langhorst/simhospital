// Copyright 2020 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package files supports reading files from local directories.
package files

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"
)

// gcsBucketPrefix is the prefix of Google Cloud Storage paths, which are no
// longer supported. It is kept to give a clear error for old configurations.
const gcsBucketPrefix = "gs://"

// File represents a file.
type File interface {
	Read(ctx context.Context) ([]byte, error)
	Name() string
	FullPath() string
}

// List lists files in the directory specified by the path.
func List(_ context.Context, path string) ([]File, error) {
	if err := checkNotGCS(path); err != nil {
		return nil, err
	}
	return listLocalFiles(path)
}

// Read reads the file specified by the path.
func Read(_ context.Context, path string) ([]byte, error) {
	if err := checkNotGCS(path); err != nil {
		return nil, err
	}
	return readLocalFile(path)
}

func checkNotGCS(path string) error {
	if strings.HasPrefix(path, gcsBucketPrefix) {
		return fmt.Errorf("cannot read %s: Google Cloud Storage paths are not supported; use a local path", path)
	}
	return nil
}

func listLocalFiles(path string) ([]File, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var files []File
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		files = append(files, localFile{path, e.Name()})
	}
	return files, nil
}

type localFile struct {
	dirName  string
	fileName string
}

func (f localFile) Name() string {
	return f.fileName
}

func (f localFile) FullPath() string {
	return path.Join(f.dirName, f.fileName)
}

func (f localFile) Read(_ context.Context) ([]byte, error) {
	return readLocalFile(f.FullPath())
}

func readLocalFile(path string) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("can't read local file; %s is a directory", path)
	}
	return os.ReadFile(path)
}
