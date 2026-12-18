package apitypes

import (
	"os"
	"path/filepath"
	"strings"
)

// imageMediaTypes is the one catalog of image extensions gocode accepts as
// chat attachments, mapped to the media type sent to the provider. The REPL
// and the TUI each carried their own copy of the extension list, and
// UserImageAndText spelled the same set out a third time as a switch; adding
// a format meant editing all three, and a missed copy would have made one
// frontend silently ignore an image the other accepted (or send it labelled
// as PNG).
var imageMediaTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
}

// DefaultImagePrompt is the question asked about an attached image when the
// user typed nothing but the image path.
const DefaultImagePrompt = "What's in this image?"

// ImageMediaType returns the provider media type for an image path, matched
// case-insensitively by extension. An unrecognised extension reports PNG,
// which is what UserImageAndText has always sent for one.
func ImageMediaType(imagePath string) string {
	if mediaType, ok := imageMediaTypes[strings.ToLower(filepath.Ext(imagePath))]; ok {
		return mediaType
	}
	return "image/png"
}

// FindImagePath returns the first word in input that names an existing file
// with a supported image extension, or "" if there is none. The word is
// returned exactly as typed; only the extension check folds case.
func FindImagePath(input string) string {
	for _, word := range strings.Fields(input) {
		lower := strings.ToLower(word)
		for ext := range imageMediaTypes {
			if strings.HasSuffix(lower, ext) {
				if _, err := os.Stat(word); err == nil {
					return word
				}
			}
		}
	}
	return ""
}

// UserImagePrompt turns a line of user input into an image message when the
// line mentions an existing image file: the path is stripped from the text,
// and a line that was only the path asks DefaultImagePrompt. The boolean
// reports whether an image was found at all; when it is false the message is
// the zero value and the caller sends the input as plain text. A found image
// that cannot be read reports the error with the boolean still true.
func UserImagePrompt(input string) (InputMessage, bool, error) {
	imagePath := FindImagePath(input)
	if imagePath == "" {
		return InputMessage{}, false, nil
	}
	textPart := strings.TrimSpace(strings.Replace(input, imagePath, "", 1))
	if textPart == "" {
		textPart = DefaultImagePrompt
	}
	msg, err := UserImageAndText(textPart, imagePath)
	return msg, true, err
}
