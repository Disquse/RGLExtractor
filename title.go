package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"io"
	"os"
	"path/filepath"
)

var (
	errInvalidMagic     = errors.New("title: invalid file magic")
	errUnknownVersion   = errors.New("title: unknown version")
	errSizeMismatch     = errors.New("title: buffer size mismatch")
	errBufferTooSmall   = errors.New("title: buffer is too small")
	errBufferNotAligned = errors.New("title: buffer is not aligned")
	errBadPadding       = errors.New("title: invalid padding")
)

const (
	titleFileMagic = "RGLM"
)

type rglTitle struct {
	Name    string
	Magic   []byte
	Version uint32
	Length  uint32
	Data    []byte
}

func ReadTitleFromFile(filePath string) (*rglTitle, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	title, err := ReadTitleFromBuffer(content)
	if err != nil {
		return nil, err
	}

	// Get title name from file path
	title.Name = getTitleFileName(filePath)

	return title, nil
}

func ReadTitleFromBuffer(content []byte) (*rglTitle, error) {
	buffer := bytes.NewBuffer(content)
	reader := NewReader(buffer)

	magic := make([]byte, 4)
	_, err := reader.Read(magic)
	if err != nil {
		return nil, err
	}

	if string(magic) != titleFileMagic {
		return nil, errInvalidMagic
	}

	version, err := reader.ReadUint32()
	if err != nil {
		return nil, err
	}

	length, err := reader.ReadUint32()
	if err != nil {
		return nil, err
	}

	if version != 1 || length > uint32(len(content)) {
		return nil, errUnknownVersion
	}

	// Hardcoded offset?
	reader.SetOffset(0x50)

	data := make([]byte, length)
	size, err := reader.Read(data)
	if err != nil {
		return nil, err
	}

	if size != int(length) {
		return nil, errSizeMismatch
	}

	return &rglTitle{
		Name:    "",
		Magic:   magic,
		Version: version,
		Length:  length,
		Data:    data,
	}, nil
}

func getTitleFileName(path string) string {
	var parts []string
	for {
		dir, file := filepath.Split(path)
		if file != "" {
			parts = append([]string{file}, parts...)
		}
		if dir == "" || dir == path {
			break
		}
		path = filepath.Clean(dir)
	}

	if len(parts) < 2 {
		return ""
	}

	return parts[len(parts)-2]
}

// Remove PKCS7 padding
func stripPadding(buffer []byte, blockSize int) ([]byte, error) {
	if len(buffer) == 0 || len(buffer)%blockSize != 0 {
		return nil, errBadPadding
	}
	padLen := int(buffer[len(buffer)-1])
	if padLen == 0 || padLen > blockSize || padLen > len(buffer) {
		return nil, errBadPadding
	}

	// Verify all padding bytes
	for i := 0; i < padLen; i++ {
		if buffer[len(buffer)-1-i] != byte(padLen) {
			return nil, errBadPadding
		}
	}

	return buffer[:len(buffer)-padLen], nil
}

func (title *rglTitle) decrypt() (string, error) {
	key := make([]byte, 32)

	if len(title.Data) < aes.BlockSize*2 {
		return "", errBufferTooSmall
	}

	iv := title.Data[:aes.BlockSize]
	buffer := title.Data[aes.BlockSize:]

	if len(buffer)%aes.BlockSize != 0 {
		return "", errBufferNotAligned
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	content := make([]byte, len(buffer))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(content, buffer)

	content, err = stripPadding(content, aes.BlockSize)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
