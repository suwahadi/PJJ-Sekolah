package discussion_test

import (
	"context"
	"testing"

	"pjj/internal/app/apptest"
	"pjj/internal/modules/discussion"
	"pjj/internal/platform/database"
	"pjj/internal/platform/fault"
)

func TestThreadsPostsAndModeration(t *testing.T) {
	env := apptest.New(t)
	ctx := context.Background()
	school := env.School(t)
	teacher := school.Teacher(t)
	room, otherRoom := school.Room(t, teacher, 2), school.Room(t, school.Teacher(t), 1)
	alice, bob, outsider := room.Students[0], room.Students[1], otherRoom.Students[0]

	_, err := env.Discussions.CreateThread(ctx, alice, room.ID, discussion.ThreadInput{Title: " ", Body: "Isi"})
	if e, ok := fault.As(err); !ok || e.Fields["title"] != fault.CodeRequired {
		t.Fatalf("title is required, got %v", err)
	}
	if _, err := env.Discussions.CreateThread(ctx, outsider, room.ID, discussion.ThreadInput{Title: "Halo", Body: "Isi"}); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("outsiders cannot post, got %v", err)
	}
	thread, err := env.Discussions.CreateThread(ctx, alice, room.ID, discussion.ThreadInput{Title: "Soal nomor 3", Body: "Bagaimana caranya?"})
	if err != nil {
		t.Fatal(err)
	}
	if !thread.CanDelete || thread.CanPin || thread.Author.Role != "student" {
		t.Fatalf("author permissions wrong: %+v", thread)
	}
	second, err := env.Discussions.CreateThread(ctx, bob, room.ID, discussion.ThreadInput{Title: "Tugas", Body: "Kapan dikumpulkan?"})
	if err != nil {
		t.Fatal(err)
	}

	reply, err := env.Discussions.CreatePost(ctx, teacher, thread.ID, "Gunakan rumus luas.")
	if err != nil {
		t.Fatal(err)
	}
	bobReply, err := env.Discussions.CreatePost(ctx, bob, thread.ID, "Terima kasih, Bu.")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Discussions.CreatePost(ctx, outsider, thread.ID, "Ikut"); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("outsiders cannot reply, got %v", err)
	}
	if _, err := env.Discussions.Posts(ctx, outsider, thread.ID, nil, database.Page{Limit: 10}); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("outsiders cannot read, got %v", err)
	}

	page, err := env.Discussions.Posts(ctx, alice, thread.ID, nil, database.Page{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].ID != reply.ID {
		t.Fatalf("posts must be oldest first with one extra row for the cursor: %+v", page)
	}
	rest, err := env.Discussions.Posts(ctx, alice, thread.ID, nil, database.Page{Limit: 10, After: &page[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(rest) != 1 || rest[0].ID != bobReply.ID || rest[0].CanDelete {
		t.Fatalf("cursor page wrong or permissions leaked: %+v", rest)
	}

	if _, err := env.Discussions.PinThread(ctx, alice, thread.ID, true); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students cannot pin, got %v", err)
	}
	if _, err := env.Discussions.PinThread(ctx, teacher, thread.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Discussions.PinPost(ctx, env.Admin, reply.ID, true); err != nil {
		t.Fatal(err)
	}
	pinned := true
	threads, err := env.Discussions.Threads(ctx, bob, room.ID, &pinned, database.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 1 || threads[0].ID != thread.ID || threads[0].PostCount != 2 {
		t.Fatalf("pinned thread list wrong: %+v", threads)
	}
	pinnedPosts, err := env.Discussions.Posts(ctx, bob, thread.ID, &pinned, database.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(pinnedPosts) != 1 || pinnedPosts[0].ID != reply.ID {
		t.Fatalf("pinned post list wrong: %+v", pinnedPosts)
	}

	if err := env.Discussions.DeletePost(ctx, alice, bobReply.ID); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students cannot delete others' posts, got %v", err)
	}
	if err := env.Discussions.DeletePost(ctx, teacher, bobReply.ID); err != nil {
		t.Fatal(err)
	}
	refreshed, err := env.Discussions.Thread(ctx, alice, thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.PostCount != 1 {
		t.Fatalf("deleted posts must not count, got %d", refreshed.PostCount)
	}
	if err := env.Discussions.DeleteThread(ctx, alice, second.ID); !fault.HasCode(err, fault.ErrForbidden.Code) {
		t.Fatalf("students cannot delete others' threads, got %v", err)
	}
	if err := env.Discussions.DeleteThread(ctx, bob, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Discussions.Thread(ctx, teacher, second.ID); !fault.HasCode(err, fault.ErrNotFound.Code) {
		t.Fatalf("deleted thread must be hidden, got %v", err)
	}
	all, err := env.Discussions.Threads(ctx, teacher, room.ID, nil, database.Page{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || !all[0].CanPin || !all[0].CanDelete {
		t.Fatalf("teacher must moderate remaining thread: %+v", all)
	}
}
