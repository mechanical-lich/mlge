package task

import (
	"slices"
	"sort"
	"time"

	"github.com/mechanical-lich/mlge/utility"
)

type TaskAction string

// StopDelay is how long a stopped task (Stop) is kept from being handed out
// again, by the task clock (see SetClock).
var StopDelay = 5 * time.Second

// clock is the task clock: what Stop, ReQueue and the stop delay read the
// time from. It is the wall clock unless a game sets its own.
var clock = time.Now

// SetClock sets the task clock, which stamps stopped and re-queued tasks and
// times the stop delay. A game whose simulation can run faster than real
// time (headless tests, fast-forward) should give it game time, so a stopped
// task waits the same number of game ticks every run; on the wall clock it
// waits however many ticks fit in StopDelay of real time, which depends on
// CPU load. nil restores the wall clock.
func SetClock(now func() time.Time) {
	if now == nil {
		now = time.Now
	}
	clock = now
}

// Now is the task clock's time, for stamping a new task's Created.
func Now() time.Time { return clock() }

type Task struct {
	X               int
	Y               int
	Z               int
	Action          TaskAction
	Data            any
	Escalated       bool
	Completed       bool
	InProgress      bool
	Created         time.Time
	ManuallyStopped bool
	// Interruptible marks tasks that the NeedsSystem may preempt (e.g. when a
	// colonist becomes too exhausted). Combat and sleep tasks leave this false.
	Interruptible bool
}

// Mark a task as in progress
func (t *Task) Start() {
	t.InProgress = true
	t.ManuallyStopped = false
}

// If a task can't be completed call Stop to put it back in the queue
func (t *Task) Stop() {
	t.InProgress = false
	t.Escalated = false
	t.ManuallyStopped = true
	t.Created = clock()
}

// ReQueue puts the task back in the queue without the restart delay
func (t *Task) ReQueue() {
	t.InProgress = false
	t.Escalated = false
	t.Created = clock()
}

// Mark a task as complete.  Completed tasks get automatically cleaned up.
func (t *Task) Complete() {
	//log.Printf("Task to %s completed at %s at [%d,%d,%d]", t.Action, t.Created.String(), t.X, t.Y, t.Z)
	t.Completed = true
}

/*
The task scheduler's job is to store all current tasks and give out tasks based on
priority and age.

Tasks that get started then stopped get put on the bottom of the queue.
Tasks that are completed get cleaned up automatically.
*/
type TaskScheduler struct {
	tasks []*Task
}

// Add a new task
func (ts *TaskScheduler) AddTask(task *Task) {
	ts.tasks = append(ts.tasks, task)
}

// Get all tasks
func (ts *TaskScheduler) GetTasks() []*Task {
	return ts.tasks
}

// Removes a task from the queue
func (ts *TaskScheduler) RemoveTask(task *Task) {
	for i, t := range ts.tasks {
		if t == task {
			ts.tasks = append(ts.tasks[:i], ts.tasks[i+1:]...)
			break
		}
	}
}

// Removes all currently scheduled tasks
func (ts *TaskScheduler) ClearTasks() {
	ts.tasks = []*Task{}
}

// Sort tasks by creation date by prioritize escalated tasks. Tasks created at
// the same time keep their order, so the queue is the same every run (a game
// clock stamps every task of one tick alike).
func (ts *TaskScheduler) SortTasks() {
	sort.SliceStable(ts.tasks, func(i, j int) bool {
		if ts.tasks[i].Escalated != ts.tasks[j].Escalated {
			return ts.tasks[i].Escalated
		}
		return ts.tasks[i].Created.Before(ts.tasks[j].Created)
	})

	// Clean up the completed tasks
	for i := len(ts.tasks) - 1; i >= 0; i-- {
		if ts.tasks[i].Completed {
			ts.tasks = append(ts.tasks[:i], ts.tasks[i+1:]...)
		}
	}
}

// Get the next task.   If allowed list is empty any task is picked.
// The task will be marked as "started" before it is returned.  It is up to the caller to mark it as completed
// or to stop it if it can't be completed.
func (ts *TaskScheduler) GetNextTask(allowed_tasks ...TaskAction) *Task {
	t := ts.PeekNextTask(allowed_tasks...)
	if t != nil {
		t.Start()
	}

	return t
}

func (ts *TaskScheduler) GetClosestNextTask(x, y, z int, allowed_tasks ...TaskAction) *Task {
	t := ts.PeekClosestNextTask(x, y, z, allowed_tasks...)
	if t != nil {
		t.Start()
	}

	return t
}

func (ts *TaskScheduler) PeekClosestNextTask(x, y, z int, allowed_tasks ...TaskAction) *Task {
	ts.SortTasks()
	if len(ts.tasks) == 0 {
		return nil
	}

	now := clock()
	var closestTask *Task
	minDist := int(^uint(0) >> 1) // Max int

	for _, task := range ts.tasks {
		if (len(allowed_tasks) == 0 || slices.Contains(allowed_tasks, task.Action)) &&
			!task.Completed && !task.InProgress {

			// Only allow manually stopped tasks once StopDelay has passed since they were stopped
			if task.ManuallyStopped && now.Sub(task.Created) < StopDelay {
				continue
			}

			// Manhattan distance
			dist := utility.Abs(task.X-x) + utility.Abs(task.Y-y) + utility.Abs(task.Z-z)

			// If this task is closer, or if it's the same distance but higher priority (earlier in sorted list)
			if closestTask == nil || dist < minDist {
				closestTask = task
				minDist = dist
			}
		}
	}

	return closestTask
}

// PeekNextTask returns the next task without marking it as started.
func (ts *TaskScheduler) PeekNextTask(allowed_tasks ...TaskAction) *Task {
	ts.SortTasks()
	if len(ts.tasks) == 0 {
		return nil
	}

	now := clock()

	for i := 0; i < len(ts.tasks); i++ {
		task := ts.tasks[i]

		if (len(allowed_tasks) == 0 || slices.Contains(allowed_tasks, task.Action)) &&
			!task.Completed && !task.InProgress {

			// Only allow manually stopped tasks once StopDelay has passed since they were stopped
			if task.ManuallyStopped && now.Sub(task.Created) < StopDelay {
				continue
			}

			return task
		}
	}

	return nil
}

func (ts *TaskScheduler) Count() int {
	return len(ts.tasks)
}
