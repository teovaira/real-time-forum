package chat

import (
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"real-time-forum/internal/clock"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

// TestMain runs the package in a zone that is not UTC. On a machine set to UTC,
// a time stored as local time would look exactly like a correct one.
func TestMain(m *testing.M) {
	time.Local = time.FixedZone("UTC+3", 3*60*60)
	m.Run()
}

func TestSaveMessageStoresAndReturnsTheMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "plain text", body: "hello"},
		{name: "Greek and emoji", body: "γεια 🎌"},
		{name: "SQL and HTML are only text", body: `'); DROP TABLE messages; -- <b>hi</b>`},
		{name: "not trimmed again", body: "  padded  "},
		// The body rules belong to the caller, so even this one is stored.
		{name: "not validated again", body: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			alice := testutil.CreateUser(t, db, "alice")
			bob := testutil.CreateUser(t, db, "bob")
			// Stored times have whole seconds.
			start := time.Now().Truncate(time.Second)

			// The second user sends, so swapped ids cannot pass.
			got, err := SaveMessage(db, bob.ID, alice.ID, tt.body)
			if err != nil {
				t.Fatalf("SaveMessage returned an error: %v", err)
			}

			var (
				senderID, receiverID int64
				body, createdAt      string
			)
			err = db.QueryRow(
				"SELECT sender_id, receiver_id, body, created_at FROM messages WHERE id = ?", got.ID,
			).Scan(&senderID, &receiverID, &body, &createdAt)
			if err != nil {
				t.Fatalf("reading message %d back: %v", got.ID, err)
			}
			if senderID != bob.ID || receiverID != alice.ID || body != tt.body {
				t.Errorf("stored (%d, %d, %q), want (%d, %d, %q)",
					senderID, receiverID, body, bob.ID, alice.ID, tt.body)
			}

			stored, err := clock.Parse(createdAt)
			if err != nil {
				t.Fatalf("parsing the stored time %q: %v", createdAt, err)
			}
			if stored.Before(start) || stored.After(time.Now()) {
				t.Errorf("stored time %v is not the time of the call", stored)
			}

			want := models.Message{
				ID:             got.ID,
				SenderID:       bob.ID,
				SenderNickname: "bob",
				ReceiverID:     alice.ID,
				Body:           tt.body,
				CreatedAt:      stored,
			}
			if *got != want {
				t.Errorf("SaveMessage = %+v, want %+v", *got, want)
			}
		})
	}
}

// Unread means a NULL read_at. An empty string would look blank too, but would
// hide the message from the unread count.
func TestSaveMessageLeavesTheMessageUnread(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")

	msg, err := SaveMessage(db, alice.ID, bob.ID, "hello")
	if err != nil {
		t.Fatalf("SaveMessage returned an error: %v", err)
	}

	var readAt sql.NullString
	if err := db.QueryRow("SELECT read_at FROM messages WHERE id = ?", msg.ID).Scan(&readAt); err != nil {
		t.Fatalf("reading message %d back: %v", msg.ID, err)
	}
	if readAt.Valid {
		t.Errorf("read_at = %q, want NULL", readAt.String)
	}
}

// A time with a local offset parses to the same instant, so only the stored
// text shows that it is not in the one form every timestamp shares.
func TestSaveMessageStoresTheTimeInUTC(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")

	msg, err := SaveMessage(db, alice.ID, bob.ID, "hello")
	if err != nil {
		t.Fatalf("SaveMessage returned an error: %v", err)
	}

	var createdAt string
	err = db.QueryRow("SELECT created_at FROM messages WHERE id = ?", msg.ID).Scan(&createdAt)
	if err != nil {
		t.Fatalf("reading message %d back: %v", msg.ID, err)
	}
	if want := clock.Format(msg.CreatedAt); createdAt != want {
		t.Errorf("stored created_at = %q, want %q", createdAt, want)
	}
}

func TestSaveMessageRefusesAMessageToYourself(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")

	got, err := SaveMessage(db, alice.ID, alice.ID, "note to self")
	if !errors.Is(err, ErrSelfMessage) {
		t.Errorf("SaveMessage error = %v, want ErrSelfMessage", err)
	}
	if got != nil {
		t.Errorf("SaveMessage = %+v, want no message", *got)
	}
}

func TestSaveMessageRefusesAMissingUser(t *testing.T) {
	t.Parallel()

	const missingID = 999

	tests := []struct {
		name                 string
		senderID, receiverID int64 // 0 stands for the existing user
		wantReceiverNotFound bool
	}{
		{name: "missing receiver", receiverID: missingID, wantReceiverNotFound: true},
		// An unknown sender is a server fault, not a problem with the receiver.
		{name: "missing sender", senderID: missingID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			alice := testutil.CreateUser(t, db, "alice")
			senderID, receiverID := tt.senderID, tt.receiverID
			if senderID == 0 {
				senderID = alice.ID
			}
			if receiverID == 0 {
				receiverID = alice.ID
			}

			got, err := SaveMessage(db, senderID, receiverID, "hello")
			if err == nil || got != nil {
				t.Fatalf("SaveMessage = %v, %v, want no message and an error", got, err)
			}
			if errors.Is(err, ErrReceiverNotFound) != tt.wantReceiverNotFound {
				t.Errorf("SaveMessage error = %v, want ErrReceiverNotFound: %t", err, tt.wantReceiverNotFound)
			}
		})
	}
}

// assertNames checks that a database error says which operation failed, so a
// log line can be traced, and that the cause is still wrapped inside it.
func assertNames(t *testing.T, err error, operation string) {
	t.Helper()

	if err == nil || !strings.HasPrefix(err.Error(), operation+": ") || errors.Unwrap(err) == nil {
		t.Errorf("error = %v, want the cause wrapped as %q", err, operation)
	}
}

// A swallowed error would tell the sender that a lost message was sent.
func TestSaveMessageReturnsAnInsertError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")
	// A closed database would fail at the first lookup, so a trigger makes the
	// insert alone fail.
	_, err := db.Exec(`CREATE TRIGGER refuse_messages BEFORE INSERT ON messages
		BEGIN SELECT RAISE(ABORT, 'refused'); END`)
	if err != nil {
		t.Fatalf("creating the trigger: %v", err)
	}

	got, err := SaveMessage(db, alice.ID, bob.ID, "hello")
	if got != nil {
		t.Errorf("SaveMessage = %+v, want no message", *got)
	}
	assertNames(t, err, "save message")
}

// save stores a message that a test needs to exist already.
func save(t *testing.T, db *sql.DB, senderID, receiverID int64, body string) models.Message {
	t.Helper()

	msg, err := SaveMessage(db, senderID, receiverID, body)
	if err != nil {
		t.Fatalf("saving %q: %v", body, err)
	}

	return *msg
}

func TestListMessagesReturnsTheConversationOldestFirst(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")
	carol := testutil.CreateUser(t, db, "carol")

	first := save(t, db, alice.ID, bob.ID, "one")
	second := save(t, db, bob.ID, alice.ID, "two")
	save(t, db, alice.ID, carol.ID, "to carol")
	save(t, db, carol.ID, bob.ID, "from carol")
	third := save(t, db, alice.ID, bob.ID, "three")
	want := []models.Message{first, second, third}

	tests := []struct {
		name         string
		userA, userB int64
	}{
		{name: "seen by alice", userA: alice.ID, userB: bob.ID},
		{name: "seen by bob", userA: bob.ID, userB: alice.ID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, hasMore, err := ListMessages(db, tt.userA, tt.userB, 0, 10)
			if err != nil {
				t.Fatalf("ListMessages returned an error: %v", err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("ListMessages = %+v, want %+v", got, want)
			}
			if hasMore {
				t.Error("hasMore = true, want false")
			}
		})
	}
}

// A nil slice would reach the client as null instead of an empty list.
func TestListMessagesReturnsAnEmptySliceWithNoMessages(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")

	got, hasMore, err := ListMessages(db, alice.ID, bob.ID, 0, 10)
	if err != nil {
		t.Fatalf("ListMessages returned an error: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("ListMessages = %#v, want an empty, non-nil slice", got)
	}
	if hasMore {
		t.Error("hasMore = true, want false")
	}
}

func TestListMessagesRefusesALimitBelowOne(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		limit int
	}{
		{name: "zero", limit: 0},
		{name: "negative", limit: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			// A closed database fails any query with its own error, so only a
			// check made before the query can name the limit.
			if err := db.Close(); err != nil {
				t.Fatalf("closing the database: %v", err)
			}

			_, _, err := ListMessages(db, 1, 2, 0, tt.limit)
			if err == nil || !strings.Contains(err.Error(), "limit") {
				t.Errorf("ListMessages with limit %d: error = %v, want one about the limit", tt.limit, err)
			}
		})
	}
}

// A swallowed error would look like a conversation with no messages.
func TestListMessagesReturnsADatabaseError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// A closed database is the simplest way to make the query fail.
	if err := db.Close(); err != nil {
		t.Fatalf("closing the database: %v", err)
	}

	_, _, err := ListMessages(db, 1, 2, 0, 10)
	assertNames(t, err, "list messages")
}

// saveConversation stores count messages that alternate between two users, so
// a query that pages only one direction cannot pass.
func saveConversation(t *testing.T, db *sql.DB, userA, userB int64, count int) []models.Message {
	t.Helper()

	messages := make([]models.Message, 0, count)
	for i := range count {
		sender, receiver := userA, userB
		if i%2 == 1 {
			sender, receiver = userB, userA
		}
		messages = append(messages, save(t, db, sender, receiver, strconv.Itoa(i+1)))
	}

	return messages
}

// messageIDs keeps a failed comparison of whole pages readable.
func messageIDs(messages []models.Message) []int64 {
	ids := make([]int64, len(messages))
	for i, m := range messages {
		ids[i] = m.ID
	}

	return ids
}

func TestListMessagesReturnsTheNewestUpToTheLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		saved       int
		limit       int
		wantHasMore bool
	}{
		{name: "exactly the limit", saved: 10, limit: 10},
		{name: "one over the limit", saved: 11, limit: 10, wantHasMore: true},
		{name: "the smallest limit", saved: 2, limit: 1, wantHasMore: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			alice := testutil.CreateUser(t, db, "alice")
			bob := testutil.CreateUser(t, db, "bob")
			saved := saveConversation(t, db, alice.ID, bob.ID, tt.saved)
			want := saved[len(saved)-tt.limit:]

			got, hasMore, err := ListMessages(db, alice.ID, bob.ID, 0, tt.limit)
			if err != nil {
				t.Fatalf("ListMessages returned an error: %v", err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("ListMessages ids = %v, want %v", messageIDs(got), messageIDs(want))
			}
			if hasMore != tt.wantHasMore {
				t.Errorf("hasMore = %t, want %t", hasMore, tt.wantHasMore)
			}
		})
	}
}

func TestListMessagesPagesBackwards(t *testing.T) {
	t.Parallel()

	// The pages are listed, so a cursor that is ignored cannot loop for ever.
	tests := []struct {
		name      string
		saved     int
		pageSizes []int
	}{
		{name: "two full pages", saved: 20, pageSizes: []int{10, 10}},
		{name: "one message left for a third page", saved: 21, pageSizes: []int{10, 10, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewTestDB(t)
			alice := testutil.CreateUser(t, db, "alice")
			bob := testutil.CreateUser(t, db, "bob")
			saved := saveConversation(t, db, alice.ID, bob.ID, tt.saved)

			var beforeID int64
			end := len(saved)
			for page, size := range tt.pageSizes {
				want := saved[end-size : end]
				end -= size

				got, hasMore, err := ListMessages(db, alice.ID, bob.ID, beforeID, 10)
				if err != nil {
					t.Fatalf("page %d: %v", page+1, err)
				}
				if !slices.Equal(got, want) {
					t.Errorf("page %d ids = %v, want %v", page+1, messageIDs(got), messageIDs(want))
				}
				if hasMore != (end > 0) {
					t.Errorf("page %d hasMore = %t, want %t", page+1, hasMore, end > 0)
				}
				// The next page starts before the oldest message of this one.
				beforeID = want[0].ID
			}
		})
	}
}

// A server clock that steps backwards must not reorder a conversation.
func TestListMessagesOrdersByIDNotByTime(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")

	// Inserted by hand, because SaveMessage sets the time itself. Each message
	// is older by the clock than the one before it.
	times := []string{"2026-12-03T10:00:00Z", "2026-12-02T10:00:00Z", "2026-12-01T10:00:00Z"}
	for _, createdAt := range times {
		_, err := db.Exec(
			"INSERT INTO messages (sender_id, receiver_id, body, created_at) VALUES (?, ?, 'hi', ?)",
			alice.ID, bob.ID, createdAt,
		)
		if err != nil {
			t.Fatalf("inserting a message of %s: %v", createdAt, err)
		}
	}

	got, _, err := ListMessages(db, alice.ID, bob.ID, 0, 2)
	if err != nil {
		t.Fatalf("ListMessages returned an error: %v", err)
	}
	if ids, want := messageIDs(got), []int64{2, 3}; !slices.Equal(ids, want) {
		t.Errorf("ListMessages ids = %v, want %v", ids, want)
	}
}

// readAt returns the stored read time of a message, invalid while it is unread.
func readAt(t *testing.T, db *sql.DB, messageID int64) sql.NullString {
	t.Helper()

	var value sql.NullString
	if err := db.QueryRow("SELECT read_at FROM messages WHERE id = ?", messageID).Scan(&value); err != nil {
		t.Fatalf("reading message %d back: %v", messageID, err)
	}

	return value
}

func TestMarkConversationReadMarksOnlyWhatTheViewerReceived(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")
	carol := testutil.CreateUser(t, db, "carol")

	received := []models.Message{
		save(t, db, bob.ID, alice.ID, "one"),
		save(t, db, bob.ID, alice.ID, "two"),
	}
	others := map[string]models.Message{
		"sent by the viewer":       save(t, db, alice.ID, bob.ID, "reply"),
		"from a third user":        save(t, db, carol.ID, alice.ID, "from carol"),
		"between two other people": save(t, db, bob.ID, carol.ID, "to carol"),
	}
	// Stored times have whole seconds.
	start := time.Now().Truncate(time.Second)

	if err := MarkConversationRead(db, alice.ID, bob.ID); err != nil {
		t.Fatalf("MarkConversationRead returned an error: %v", err)
	}

	for _, msg := range received {
		value := readAt(t, db, msg.ID)
		stored, err := clock.Parse(value.String)
		if err != nil || value.String != clock.Format(stored) {
			t.Errorf("message %q read_at = %q, want a UTC time", msg.Body, value.String)
			continue
		}
		if stored.Before(start) || stored.After(time.Now()) {
			t.Errorf("message %q read_at = %v, want the time of the call", msg.Body, stored)
		}
	}
	for name, msg := range others {
		if value := readAt(t, db, msg.ID); value.Valid {
			t.Errorf("message %s: read_at = %q, want NULL", name, value.String)
		}
	}
}

func TestMarkConversationReadKeepsAnEarlierReadTime(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	alice := testutil.CreateUser(t, db, "alice")
	bob := testutil.CreateUser(t, db, "bob")
	msg := save(t, db, bob.ID, alice.ID, "one")

	// An old time, because a second call would write the same second again.
	const earlier = "2026-12-01T10:00:00Z"
	if _, err := db.Exec("UPDATE messages SET read_at = ? WHERE id = ?", earlier, msg.ID); err != nil {
		t.Fatalf("marking message %d read: %v", msg.ID, err)
	}

	if err := MarkConversationRead(db, alice.ID, bob.ID); err != nil {
		t.Fatalf("MarkConversationRead returned an error: %v", err)
	}

	if value := readAt(t, db, msg.ID); value.String != earlier {
		t.Errorf("read_at = %q, want %q", value.String, earlier)
	}
}

// A swallowed error would be answered as success, and the unread count would
// return after a reload.
func TestMarkConversationReadReturnsADatabaseError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	// A closed database is the simplest way to make the update fail.
	if err := db.Close(); err != nil {
		t.Fatalf("closing the database: %v", err)
	}

	assertNames(t, MarkConversationRead(db, 1, 2), "mark conversation read")
}

func TestValidateMessageBodyTrims(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "plain text is kept", body: "hello", want: "hello"},
		{name: "surrounding whitespace is removed", body: " \t hello \n", want: "hello"},
		{name: "inner whitespace is kept", body: "  γεια  σου  ", want: "γεια  σου"},
		{name: "inner newline is kept", body: "first\nsecond", want: "first\nsecond"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateMessageBody(tt.body)
			if err != nil {
				t.Fatalf("ValidateMessageBody(%q) returned an error: %v", tt.body, err)
			}
			if got != tt.want {
				t.Errorf("ValidateMessageBody(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

func TestValidateMessageBodyRejectsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "empty", body: ""},
		{name: "spaces only", body: "   "},
		{name: "tabs and newlines only", body: "\t\r\n"},
		{name: "non-breaking space only", body: "\u00a0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got, err := ValidateMessageBody(tt.body); err == nil {
				t.Errorf("ValidateMessageBody(%q) = %q with no error, want an error", tt.body, got)
			}
		})
	}
}

// The bodies are too long to print, so the failures report lengths.
func TestValidateMessageBodyLimitsLength(t *testing.T) {
	t.Parallel()

	// The limit is written as a number, so a changed constant fails here.
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "1 character", body: "k"},
		{name: "2000 characters", body: strings.Repeat("a", 2000)},
		{name: "2001 characters", body: strings.Repeat("a", 2001), wantErr: true},
		{name: "2000 Greek characters", body: strings.Repeat("ω", 2000)},
		{name: "2001 Greek characters", body: strings.Repeat("ω", 2001), wantErr: true},
		{name: "2000 emoji", body: strings.Repeat("🎌", 2000)},
		{name: "2000 characters between spaces", body: "  " + strings.Repeat("a", 2000) + "  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateMessageBody(tt.body)
			if tt.wantErr {
				if err == nil {
					t.Errorf("returned %d bytes with no error, want an error", len(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("returned an error: %v", err)
			}
			if want := strings.TrimSpace(tt.body); got != want {
				t.Errorf("returned %d bytes, want the %d trimmed bytes", len(got), len(want))
			}
		})
	}
}
