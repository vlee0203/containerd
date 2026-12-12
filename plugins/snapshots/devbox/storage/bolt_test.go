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
	"fmt"
	"path/filepath"
	"testing"

	"github.com/containerd/containerd/v2/core/snapshots"
)

func newTestMetaStore(t *testing.T) *MetaStore {
	t.Helper()
	ms, err := NewMetaStore(filepath.Join(t.TempDir(), "metadata.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ms.Close() })
	return ms
}

func createTestContent(t *testing.T, ms *MetaStore, key, contentID, lvName string) {
	t.Helper()
	ctx := context.Background()
	if err := ms.WithTransaction(ctx, true, func(ctx context.Context) error {
		if _, err := CreateSnapshot(ctx, snapshots.KindActive, key, ""); err != nil {
			return err
		}
		return SetDevboxContent(ctx, key, contentID, lvName, "/mnt/"+lvName)
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUnmountKeepsContentForPause(t *testing.T) {
	ms := newTestMetaStore(t)
	ctx := context.Background()
	key, contentID, lvName := "pause-snapshot", "pause-content", "devbox-pause-content"
	createTestContent(t, ms, key, contentID, lvName)

	if err := ms.WithTransaction(ctx, true, func(ctx context.Context) error {
		if _, err := SetUnmountedWithKey(ctx, key); err != nil {
			return err
		}
		names, err := GetDevboxLvNames(ctx)
		if err != nil {
			return err
		}
		if _, ok := names[lvName]; !ok {
			return fmt.Errorf("unmounted content %s missing from active map", lvName)
		}
		got, err := GetDevboxLvName(ctx, contentID, "")
		if err != nil {
			return err
		}
		if got != lvName {
			return fmt.Errorf("GetDevboxLvName = %q, want %q", got, lvName)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitRemovalExcludesContent(t *testing.T) {
	ms := newTestMetaStore(t)
	ctx := context.Background()
	key, contentID, lvName := "removed-snapshot", "removed-content", "devbox-removed-content"
	createTestContent(t, ms, key, contentID, lvName)

	if err := ms.WithTransaction(ctx, true, func(ctx context.Context) error {
		if err := SetDevboxContentStatusRemoved(ctx, contentID); err != nil {
			return err
		}
		names, err := GetDevboxLvNames(ctx)
		if err != nil {
			return err
		}
		if _, ok := names[lvName]; ok {
			return fmt.Errorf("removed content %s still present in active map", lvName)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveDevboxContentClearsMapping(t *testing.T) {
	ms := newTestMetaStore(t)
	ctx := context.Background()
	key, contentID, lvName := "stale-snapshot", "stale-content", "devbox-stale-content"
	createTestContent(t, ms, key, contentID, lvName)

	if err := ms.WithTransaction(ctx, true, func(ctx context.Context) error {
		return RemoveDevboxContent(ctx, contentID)
	}); err != nil {
		t.Fatal(err)
	}
	if err := ms.WithTransaction(ctx, false, func(ctx context.Context) error {
		if _, err := GetDevboxLvName(ctx, contentID, ""); err == nil {
			return fmt.Errorf("content mapping for %s still present", contentID)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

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
