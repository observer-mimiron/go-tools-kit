package i18n

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadFromZip(t *testing.T) {
	path := os.Getenv("LANGUAGE_PATH")
	if path == "" {
		t.Skip("set LANGUAGE_PATH to run the external language archive test")
	}

	_, err := ReadFromZip(path)
	assert.NoError(t, err)
	_, err = json.Marshal(languages)
	assert.NoError(t, err)
}
