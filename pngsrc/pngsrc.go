// Package pngsrc extracts PlantUML source from raw input bytes.
//
// If the input begins with the PNG signature, Extract reads the embedded
// PlantUML source from a tEXt/zTXt/iTXt chunk whose keyword is "plantuml".
// Otherwise Extract returns the input as a UTF-8 string.
//
// PNGTextChunks is exposed as a general-purpose iterator over a PNG image's
// text chunks; Extract is a thin wrapper around it.
package pngsrc

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
)

const pngSignature = "\x89PNG\r\n\x1a\n"

// Keyword PlantUML writes into the PNG text chunk.
const plantumlKeyword = "plantuml"

// Maximum length, in bytes, of the chunk-length field we accept. PNG spec caps
// chunk data at 2^31-1 bytes; anything beyond that is malformed.
const maxChunkLen = 0x7FFFFFFF

// MaxDecompressedSize bounds the size of a decompressed text chunk, guarding
// against deflate-bomb inputs. PlantUML diagrams in practice are far smaller.
const MaxDecompressedSize = 16 << 20 // 16 MiB

// ErrNoPlantUMLChunk is returned when raw is a PNG that does not contain a
// text chunk with the "plantuml" keyword.
var ErrNoPlantUMLChunk = errors.New("pngsrc: no \"plantuml\" text chunk found in PNG")

// PNGTextChunk is one decoded text chunk from a PNG image.
type PNGTextChunk struct {
	Keyword string
	Text    string
}

// Extract returns the PlantUML source contained in what source reads.
//
// When it is not a PNG, the bytes are returned verbatim as a string.
// When it is a PNG, the first tEXt/zTXt/iTXt chunk with keyword "plantuml"
// is decoded and returned. PNG inputs without such a chunk yield
// ErrNoPlantUMLChunk.
func Extract(source io.Reader) (string, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return "", fmt.Errorf("pngsrc.Extract: %w", err)
	}
	if !bytes.HasPrefix(raw, []byte(pngSignature)) {
		return string(raw), nil
	}
	for chunk, err := range PNGTextChunks(bytes.NewReader(raw)) {
		if err != nil {
			return "", fmt.Errorf("pngsrc.Extract: %w", err)
		}
		if chunk.Keyword == plantumlKeyword {
			return chunk.Text, nil
		}
	}
	return "", ErrNoPlantUMLChunk
}

// ReadFile is the PlantUML source of the file at path: a .puml file, or a
// .png PlantUML rendered with its source embedded (Extract).
func ReadFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("pngsrc.ReadFile: %w", err)
	}
	src, err := Extract(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("pngsrc.ReadFile: %s: %w", path, err)
	}
	return src, nil
}

// PNGTextChunks yields each tEXt/zTXt/iTXt chunk's decoded keyword and text in
// the order they appear. Iteration stops at the IEND chunk or end of input.
//
// For non-PNG inputs the sequence is empty. Input that cannot be read
// yields an error item. Malformed PNG structure yields an
// error item and the iterator terminates; per-chunk decode errors do the same.
// Compressed text payloads are inflated up to MaxDecompressedSize bytes.
func PNGTextChunks(source io.Reader) iter.Seq2[PNGTextChunk, error] {
	return func(yield func(PNGTextChunk, error) bool) {
		raw, err := io.ReadAll(source)
		if err != nil {
			yield(PNGTextChunk{}, fmt.Errorf("pngsrc.PNGTextChunks: %w", err))
			return
		}
		if !bytes.HasPrefix(raw, []byte(pngSignature)) {
			return
		}
		body := raw[len(pngSignature):]
		for pos := 0; pos < len(body); {
			if len(body)-pos < 8 {
				yield(PNGTextChunk{}, fmt.Errorf("pngsrc.PNGTextChunks: truncated PNG chunk header at offset %d", pos))
				return
			}
			length := binary.BigEndian.Uint32(body[pos : pos+4])
			if length > maxChunkLen {
				yield(PNGTextChunk{}, fmt.Errorf("pngsrc.PNGTextChunks: chunk length %d exceeds PNG maximum", length))
				return
			}
			typ := string(body[pos+4 : pos+8])
			dataStart := pos + 8
			if uint64(dataStart)+uint64(length)+4 > uint64(len(body)) {
				yield(PNGTextChunk{}, fmt.Errorf("pngsrc.PNGTextChunks: chunk %q length %d overruns input", typ, length))
				return
			}
			data := body[dataStart : dataStart+int(length)]

			if typ == "IEND" {
				return
			}

			var (
				chunk PNGTextChunk
				ok    bool
				err   error
			)
			switch typ {
			case "tEXt":
				chunk, ok, err = decodeTEXt(data)
			case "zTXt":
				chunk, ok, err = decodeZTXt(data)
			case "iTXt":
				chunk, ok, err = decodeITXt(data)
			}
			if err != nil {
				yield(PNGTextChunk{}, err)
				return
			}
			if ok {
				if !yield(chunk, nil) {
					return
				}
			}

			pos = dataStart + int(length) + 4 // data + CRC
		}
	}
}

func decodeTEXt(data []byte) (PNGTextChunk, bool, error) {
	keyword, rest, err := splitAtNUL(data)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeTEXt: %w", err)
	}
	return PNGTextChunk{Keyword: keyword, Text: string(rest)}, true, nil
}

func decodeZTXt(data []byte) (PNGTextChunk, bool, error) {
	keyword, rest, err := splitAtNUL(data)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeZTXt: %w", err)
	}
	if len(rest) < 1 {
		return PNGTextChunk{}, false, errors.New("pngsrc.decodeZTXt: missing compression method byte")
	}
	if rest[0] != 0 {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeZTXt: unsupported compression method %d", rest[0])
	}
	text, err := InflateBounded(rest[1:], MaxDecompressedSize)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeZTXt: %w", err)
	}
	return PNGTextChunk{Keyword: keyword, Text: text}, true, nil
}

func decodeITXt(data []byte) (PNGTextChunk, bool, error) {
	keyword, rest, err := splitAtNUL(data)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeITXt: %w", err)
	}
	if len(rest) < 2 {
		return PNGTextChunk{}, false, errors.New("pngsrc.decodeITXt: missing compression flag/method")
	}
	compFlag, compMethod := rest[0], rest[1]
	rest = rest[2:]
	if compFlag != 0 && compFlag != 1 {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeITXt: invalid compression flag %d", compFlag)
	}
	if compFlag == 1 && compMethod != 0 {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeITXt: unsupported compression method %d", compMethod)
	}
	// Skip language tag (null-terminated) and translated keyword (null-terminated).
	_, rest, err = splitAtNUL(rest)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeITXt: language tag: %w", err)
	}
	_, rest, err = splitAtNUL(rest)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeITXt: translated keyword: %w", err)
	}
	if compFlag == 0 {
		return PNGTextChunk{Keyword: keyword, Text: string(rest)}, true, nil
	}
	text, err := InflateBounded(rest, MaxDecompressedSize)
	if err != nil {
		return PNGTextChunk{}, false, fmt.Errorf("pngsrc.decodeITXt: %w", err)
	}
	return PNGTextChunk{Keyword: keyword, Text: text}, true, nil
}

func splitAtNUL(data []byte) (string, []byte, error) {
	i := bytes.IndexByte(data, 0)
	if i < 0 {
		return "", nil, errors.New("pngsrc.splitAtNUL: missing NUL terminator")
	}
	return string(data[:i]), data[i+1:], nil
}

// InflateBounded decompresses zlib-encoded bytes with a hard cap on output
// length, returning an error if the output would exceed max bytes.
//
// The cap defends against deflate-bomb inputs. Pass MaxDecompressedSize for
// PNG text-chunk decoding; other callers may pick a different limit.
func InflateBounded(compressed []byte, max int64) (string, error) {
	r, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return "", fmt.Errorf("pngsrc.InflateBounded: %w", err)
	}
	defer func() { _ = r.Close() }()
	limited := io.LimitReader(r, max+1)
	out, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("pngsrc.InflateBounded: %w", err)
	}
	if int64(len(out)) > max {
		return "", fmt.Errorf("pngsrc.InflateBounded: decompressed text exceeds %d bytes", max)
	}
	return string(out), nil
}
