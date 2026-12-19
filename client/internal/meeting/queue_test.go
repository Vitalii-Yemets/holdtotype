package meeting

import (
	"context"
	"reflect"
	"testing"
)

func stages(q *Queue) []string {
	out := []string{}
	for _, j := range q.Work() {
		out = append(out, j.ID+":"+j.Stage)
	}
	return out
}

func wantStages(t *testing.T, q *Queue, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := stages(q); !reflect.DeepEqual(got, want) {
		t.Fatalf("queue %v, want %v", got, want)
	}
}

func begin(t *testing.T, q *Queue, id string) context.Context {
	t.Helper()
	ctx, j, ok := q.Start(context.Background(), id)
	if !ok || j.ID != id {
		t.Fatalf("%s did not start", id)
	}
	return ctx
}

func TestOneAfterAnother(t *testing.T) {
	q := &Queue{}
	if added, drive := q.Add(Job{ID: "a"}); !added || !drive {
		t.Fatal("the first one does not start the work")
	}
	if added, drive := q.Add(Job{ID: "b"}); !added || drive {
		t.Fatal("the second one starts the work once more")
	}
	if added, _ := q.Add(Job{ID: "a"}); added {
		t.Fatal("the same meeting is in the queue twice")
	}
	wantStages(t, q, "a:queue", "b:queue")
	if _, _, ok := q.Start(context.Background(), "b"); ok {
		t.Fatal("b overtook a")
	}
	begin(t, q, "a")
	if _, _, ok := q.Start(context.Background(), "a"); ok {
		t.Fatal("a started twice")
	}
	if added, _ := q.Add(Job{ID: "a"}); added {
		t.Fatal("a meeting in work was added")
	}
	q.Stage("a", StageRead, 1, 2)
	if w := q.Work()[0]; w.Stage != StageRead || w.Part != 1 || w.Parts != 2 {
		t.Fatalf("%+v", w)
	}
	q.Stage("b", StageWrite, 1, 1)
	wantStages(t, q, "a:read", "b:queue")
	rev := q.Rev()
	if got := q.Finish("a", ""); got != Done || q.Rev() == rev {
		t.Fatalf("%v, rev %d then %d", got, rev, q.Rev())
	}
	if q.Idle() {
		t.Fatal("idle with b in the queue")
	}
	begin(t, q, "b")
	if got := q.Finish("b", FailEmpty); got != Failed || q.Errors()["b"] != FailEmpty {
		t.Fatalf("%v %v", got, q.Errors())
	}
	if !q.Idle() {
		t.Fatal("not idle when empty")
	}
	if added, drive := q.Add(Job{ID: "b"}); !added || !drive || len(q.Errors()) != 0 {
		t.Fatal("a new attempt keeps the error or does not start the work")
	}
}

func TestStop(t *testing.T) {
	q := &Queue{}
	for _, id := range []string{"a", "b", "c"} {
		q.Add(Job{ID: id})
	}
	if !q.Stop("b") || q.Stop("b") {
		t.Fatal("stopping one that waits")
	}
	wantStages(t, q, "a:queue", "c:queue")
	ctx := begin(t, q, "a")
	if !q.Stop("a") || ctx.Err() == nil {
		t.Fatal("stopping one in work does not cancel it")
	}
	wantStages(t, q, "c:queue")
	if q.Has("a") || !q.Busy("a") {
		t.Fatal("a stopped one is still shown, or its files are free too early")
	}
	if added, _ := q.Add(Job{ID: "a"}); !added {
		t.Fatal("a stopped one cannot be started again")
	}
	if got := q.Finish("a", FailEngine); got != Stopped || len(q.Errors()) != 0 {
		t.Fatalf("%v %v", got, q.Errors())
	}
	wantStages(t, q, "c:queue", "a:queue")
	if q.Busy("x") {
		t.Fatal("an unknown one is busy")
	}
}

func TestYieldInEveryStage(t *testing.T) {
	for _, stage := range []string{StageLoad, StageRead, StageWrite} {
		q := &Queue{}
		q.Add(Job{ID: "a", Again: true})
		q.Add(Job{ID: "b"})
		ctx := begin(t, q, "a")
		q.Stage("a", stage, 2, 3)
		id, gone := q.Yield()
		if id != "a" || ctx.Err() == nil {
			t.Fatalf("%s: the work was not cancelled", stage)
		}
		q.Stage("a", StageWrite, 1, 1)
		wantStages(t, q, "a:subs", "b:queue")
		select {
		case <-gone:
			t.Fatalf("%s: gone before the work ended", stage)
		default:
		}
		if got := q.Finish("a", FailEngine); got != Yielded || len(q.Errors()) != 0 {
			t.Fatalf("%s: %v %v", stage, got, q.Errors())
		}
		<-gone
		wantStages(t, q, "a:subs", "b:queue")
		ctx = begin(t, q, "a")
		if j, _ := q.Front(); ctx.Err() != nil || !j.Again {
			t.Fatalf("%s: the second start is cancelled or forgot what it was", stage)
		}
		if got := q.Finish("a", ""); got != Done {
			t.Fatalf("%s: %v", stage, got)
		}
	}
}

func TestYieldAndStopTogether(t *testing.T) {
	q := &Queue{}
	q.Add(Job{ID: "a"})
	if id, gone := q.Yield(); id != "" || gone != nil {
		t.Fatal("a waiting one yielded")
	}
	begin(t, q, "a")
	q.Yield()
	q.Stop("a")
	if got := q.Finish("a", FailEngine); got != Stopped {
		t.Fatalf("%v", got)
	}
	wantStages(t, q)

	q.Add(Job{ID: "b"})
	begin(t, q, "b")
	q.Stop("b")
	if id, gone := q.Yield(); id != "b" || gone == nil {
		t.Fatal("subtitles do not wait for a stopped one")
	}
	if got := q.Finish("b", FailEngine); got != Stopped {
		t.Fatalf("%v", got)
	}

	q.Add(Job{ID: "c"})
	begin(t, q, "c")
	q.Yield()
	if got := q.Finish("c", ""); got != Done {
		t.Fatalf("a summary that was written before the yield is lost: %v", got)
	}
}

func TestHoldAndDrop(t *testing.T) {
	q := &Queue{}
	q.Add(Job{ID: "a"})
	q.Add(Job{ID: "b"})
	if !q.Hold("a", StageModel) || q.Hold("b", StageSubs) {
		t.Fatal("holding")
	}
	wantStages(t, q, "a:model", "b:queue")
	q.Drop("a", "model")
	if q.Errors()["a"] != "model" {
		t.Fatal(q.Errors())
	}
	begin(t, q, "b")
	if q.Hold("b", StageSubs) {
		t.Fatal("a working one was held")
	}
	q.Drop("b", "x")
	wantStages(t, q, "b:load")
	q.Forget("a")
	rev := q.Rev()
	q.Touch()
	if len(q.Errors()) != 0 || q.Rev() != rev+1 {
		t.Fatal("forgetting an error or touching the list")
	}
}
