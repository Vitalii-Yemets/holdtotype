package meeting

import (
	"context"
	"sync"
)

type Job struct {
	ID    string `json:"id"`
	Stage string `json:"stage"`
	Part  int    `json:"part"`
	Parts int    `json:"parts"`
	Again bool   `json:"-"`
	Auto  bool   `json:"-"`
}

type state struct {
	Job
	working bool
	stopped bool
	yielded bool
	cancel  context.CancelFunc
	gone    chan struct{}
}

type Queue struct {
	mu      sync.Mutex
	jobs    []*state
	errs    map[string]string
	rev     int
	driving bool
}

func (q *Queue) find(id string) (int, *state) {
	for i, j := range q.jobs {
		if j.ID == id && !j.stopped {
			return i, j
		}
	}
	return -1, nil
}

func (q *Queue) remove(i int) {
	q.jobs = append(q.jobs[:i:i], q.jobs[i+1:]...)
}

func (q *Queue) Add(j Job) (added, drive bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, old := q.find(j.ID); old != nil {
		return false, false
	}
	j.Stage, j.Part, j.Parts = StageQueue, 0, 0
	q.jobs = append(q.jobs, &state{Job: j})
	delete(q.errs, j.ID)
	drive = !q.driving
	q.driving = true
	return true, drive
}

func (q *Queue) front() *state {
	if len(q.jobs) == 0 {
		return nil
	}
	return q.jobs[0]
}

func (q *Queue) Front() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.front()
	if j == nil {
		return Job{}, false
	}
	return j.Job, true
}

func (q *Queue) Hold(id, stage string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.front()
	if j == nil || j.ID != id || j.working {
		return false
	}
	j.Stage, j.Part, j.Parts = stage, 0, 0
	return true
}

func (q *Queue) Start(parent context.Context, id string) (context.Context, Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.front()
	if j == nil || j.ID != id || j.working {
		return nil, Job{}, false
	}
	ctx, cancel := context.WithCancel(parent)
	j.working, j.yielded, j.cancel, j.gone = true, false, cancel, make(chan struct{})
	j.Stage, j.Part, j.Parts = StageLoad, 0, 0
	return ctx, j.Job, true
}

func (q *Queue) working() (int, *state) {
	for i, j := range q.jobs {
		if j.working {
			return i, j
		}
	}
	return -1, nil
}

func (q *Queue) Stage(id, stage string, part, parts int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	_, j := q.working()
	if j == nil || j.ID != id || j.yielded || j.stopped {
		return
	}
	j.Stage, j.Part, j.Parts = stage, part, parts
}

type Outcome int

const (
	Done Outcome = iota
	Failed
	Stopped
	Yielded
)

func (q *Queue) Finish(id, code string) Outcome {
	q.mu.Lock()
	defer q.mu.Unlock()
	i, j := q.working()
	if j == nil || j.ID != id {
		return Stopped
	}
	j.cancel()
	close(j.gone)
	j.working = false
	if j.stopped {
		q.remove(i)
		return Stopped
	}
	if j.yielded && code != "" {
		j.yielded = false
		return Yielded
	}
	q.remove(i)
	if code != "" {
		q.fail(id, code)
		return Failed
	}
	q.rev++
	return Done
}

func (q *Queue) fail(id, code string) {
	if q.errs == nil {
		q.errs = map[string]string{}
	}
	q.errs[id] = code
}

func (q *Queue) Drop(id, code string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	i, j := q.find(id)
	if j == nil || j.working {
		return
	}
	q.remove(i)
	if code != "" {
		q.fail(id, code)
	}
}

func (q *Queue) Stop(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	i, j := q.find(id)
	if j == nil {
		return false
	}
	if !j.working {
		q.remove(i)
		return true
	}
	j.stopped = true
	j.cancel()
	return true
}

func (q *Queue) Yield() (string, <-chan struct{}) {
	q.mu.Lock()
	defer q.mu.Unlock()
	_, j := q.working()
	if j == nil {
		return "", nil
	}
	if !j.stopped {
		j.yielded = true
		j.Stage, j.Part, j.Parts = StageSubs, 0, 0
	}
	j.cancel()
	return j.ID, j.gone
}

func (q *Queue) Idle() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.jobs) > 0 {
		return false
	}
	q.driving = false
	return true
}

func (q *Queue) Has(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	_, j := q.find(id)
	return j != nil
}

func (q *Queue) Busy(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, j := range q.jobs {
		if j.ID == id {
			return true
		}
	}
	return false
}

func (q *Queue) Work() []Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := []Job{}
	for _, j := range q.jobs {
		if !j.stopped {
			out = append(out, j.Job)
		}
	}
	return out
}

func (q *Queue) Errors() map[string]string {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make(map[string]string, len(q.errs))
	for k, v := range q.errs {
		out[k] = v
	}
	return out
}

func (q *Queue) Forget(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.errs, id)
}

func (q *Queue) Touch() {
	q.mu.Lock()
	q.rev++
	q.mu.Unlock()
}

func (q *Queue) Rev() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.rev
}
