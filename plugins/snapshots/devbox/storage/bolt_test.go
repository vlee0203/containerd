//go:build linux

/*
   Copyright The containerd Authors.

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

package storage

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/containerd/containerd/v2/core/snapshots"
)

func TestReadOnlyTransactionDoesNotCreateBuckets(t *testing.T) {
	ms, err := NewMetaStore(filepath.Join(t.TempDir(), "metadata.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ms.Close()

	ctx := context.Background()
	key := "test-snapshot"
	if err := ms.WithTransaction(ctx, true, func(ctx context.Context) error {
		_, err := CreateSnapshot(ctx, snapshots.KindActive, key, "")
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if err := ms.WithTransaction(ctx, false, func(ctx context.Context) error {
		if _, _, _, err := GetInfo(ctx, key); err != nil {
			return err
		}
		if _, _, err := GetSnapshotDevboxInfo(ctx, key); err != nil {
			return err
		}
		return WalkInfo(ctx, func(context.Context, snapshots.Info) error {
			return nil
		})
	}); err != nil {
		t.Fatalf("read-only transaction failed: %v", err)
	}
}
