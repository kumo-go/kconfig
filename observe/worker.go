// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package observe

import (
	"sync"

	"github.com/kumo-go/status"
)

const defaultWorkerQueueSize = 16

type worker struct {
	events chan Item

	mu          sync.RWMutex
	standard    string
	initialized bool
	receiver    Receiver
	started     bool
	routineOnce sync.Once
}

func newWorker() *worker {
	return &worker{
		events: make(chan Item, defaultWorkerQueueSize),
	}
}

func (w *worker) getStandard() string {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.standard
}

func (w *worker) applyStandard(item Item) status.Status {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.standard != item.Standard {
		return status.AbortedErrorf(
			"configuration standard has changed",
		)
	}

	w.standard = item.NewConfig
	w.initialized = true

	return status.OkStatus()
}

func (w *worker) start(receiver Receiver) status.Status {
	if receiver == nil {
		return status.InvalidArgumentErrorf(
			"configuration receiver must not be nil",
		)
	}

	w.mu.Lock()

	if w.started {
		w.mu.Unlock()
		return status.FailedPreconditionErrorf(
			"worker is already running",
		)
	}

	w.receiver = receiver
	w.started = true

	w.mu.Unlock()

	w.routineOnce.Do(func() {
		go w.run()
	})

	return status.OkStatus()
}

func (w *worker) stop() status.Status {
	w.mu.Lock()
	w.started = false
	w.receiver = nil
	w.mu.Unlock()

	return status.OkStatus()
}

func (w *worker) enqueue(item Item) status.Status {
	w.events <- item
	return status.OkStatus()
}

func (w *worker) run() {
	for item := range w.events {
		w.mu.RLock()

		if !w.started || w.receiver == nil {
			w.mu.RUnlock()
			continue
		}

		receiver := w.receiver
		item.Standard = w.standard

		w.mu.RUnlock()

		if !receiver.ReceiveItem(item).Ok() {
			continue
		}

		w.mu.Lock()

		// Do not commit a stale event if the standard has changed
		// while the receiver was processing it.
		if w.standard == item.Standard {
			w.standard = item.NewConfig
			w.initialized = true
		}

		w.mu.Unlock()
	}
}
