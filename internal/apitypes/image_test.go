package apitypes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempImage(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte{0x89, 'P', 'N', 'G'}, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestImageMediaTypeCatalog(t *testing.T) {
	cases := map[string]string{
		"a.png":       "image/png",
		"a.jpg":       "image/jpeg",
		"a.jpeg":      "image/jpeg",
		"a.gif":       "image/gif",
		"a.webp":      "image/webp",
		"PHOTO.JPG":   "image/jpeg",
		"dir/a.WebP":  "image/webp",
		"a.bmp":       "image/png", // unrecognised: historical PNG default
		"noext":       "image/png",
		"a.png.txt":   "image/png",
	}
	for path, want := range cases {
		if got := ImageMediaType(path); got != want {
			t.Errorf("ImageMediaType(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestFindImagePath(t *testing.T) {
	png := writeTempImage(t, "cat.png")
	jpg := writeTempImage(t, "dog.JPG")

	if got := FindImagePath("look at " + png + " please"); got != png {
		t.Errorf("FindImagePath with text = %q, want %q", got, png)
	}
	// First existing image wins; the word is returned exactly as typed.
	if got := FindImagePath(jpg + " and " + png); got != jpg {
		t.Errorf("FindImagePath order/case = %q, want %q", got, jpg)
	}
	// A supported extension on a file that does not exist is not an image.
	if got := FindImagePath("see /no/such/file.png here"); got != "" {
		t.Errorf("FindImagePath missing file = %q, want empty", got)
	}
	// An existing file with an unsupported extension is not an image.
	txt := writeTempImage(t, "notes.txt")
	if got := FindImagePath("read " + txt); got != "" {
		t.Errorf("FindImagePath text file = %q, want empty", got)
	}
	if got := FindImagePath("plain text, no image"); got != "" {
		t.Errorf("FindImagePath plain = %q, want empty", got)
	}
}

func TestUserImagePromptWithText(t *testing.T) {
	png := writeTempImage(t, "cat.png")
	msg, found, err := UserImagePrompt("what breed is " + png + " ?")
	if err != nil || !found {
		t.Fatalf("UserImagePrompt = found %v, err %v", found, err)
	}
	if msg.Role != "user" || len(msg.Content) != 2 {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Content[0].Kind != "image" || msg.Content[0].Source == nil ||
		msg.Content[0].Source.MediaType != "image/png" || msg.Content[0].Source.Data == "" {
		t.Errorf("unexpected image block: %+v", msg.Content[0])
	}
	if msg.Content[1].Kind != "text" || msg.Content[1].Text != "what breed is  ?" {
		t.Errorf("unexpected text block: %+v", msg.Content[1])
	}
}

func TestUserImagePromptPathOnlyUsesDefault(t *testing.T) {
	jpg := writeTempImage(t, "dog.jpg")
	msg, found, err := UserImagePrompt(jpg)
	if err != nil || !found {
		t.Fatalf("UserImagePrompt = found %v, err %v", found, err)
	}
	if got := msg.Content[1].Text; got != DefaultImagePrompt {
		t.Errorf("default prompt = %q, want %q", got, DefaultImagePrompt)
	}
	if got := msg.Content[0].Source.MediaType; got != "image/jpeg" {
		t.Errorf("media type = %q, want image/jpeg", got)
	}
}

func TestUserImagePromptNoImage(t *testing.T) {
	msg, found, err := UserImagePrompt("just a question?")
	if err != nil || found {
		t.Fatalf("UserImagePrompt = found %v, err %v, want not found", found, err)
	}
	if msg.Role != "" || msg.Content != nil {
		t.Errorf("expected zero message, got %+v", msg)
	}
}

func TestUserImagePromptUnreadableImage(t *testing.T) {
	// A directory with an image extension passes the existence check (as it
	// did in both frontends) and then fails to read: found stays true so the
	// caller reports the error instead of sending the line as plain text.
	dir := filepath.Join(t.TempDir(), "folder.png")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	_, found, err := UserImagePrompt("look " + dir)
	if !found || err == nil {
		t.Fatalf("UserImagePrompt dir = found %v, err %v, want found with error", found, err)
	}
	if !strings.Contains(err.Error(), "reading image") {
		t.Errorf("error = %v, want reading image wrap", err)
	}
}
