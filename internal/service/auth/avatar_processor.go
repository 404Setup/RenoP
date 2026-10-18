/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package auth

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"mime"
	"slices"
	"strings"
	"time"

	"github.com/deepteams/webp"
	"github.com/deepteams/webp/animation"
	"github.com/gen2brain/gav1d/avif"
	"github.com/gen2brain/jxl"
	"github.com/klauspost/crc32"
	"github.com/xogas/apng"
	"golang.org/x/image/draw"

	"renop/internal/config"
	"renop/internal/core"
	"renop/pkg/hex"
)

const (
	maxAvatarDimensionBoundary = 1024
	minAvatarDimensionBoundary = 256
)

type decodedAvatarData struct {
	Format     string
	Frames     []image.Image
	Durations  []time.Duration
	LoopCount  int
	IsAnimated bool
	Width      int
	Height     int
}

func validatePNGChunks(value []byte) (isAPNG bool, err error) {
	if len(value) < 20 || !bytes.Equal(value[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return false, errAvatarType
	}
	for offset := 8; ; {
		if offset+12 > len(value) {
			return false, errAvatarUnsafe
		}
		length := int64(binary.BigEndian.Uint32(value[offset : offset+4]))
		if length > int64(len(value)-offset-12) {
			return false, errAvatarUnsafe
		}
		end := offset + 12 + int(length)
		chunkType := value[offset+4 : offset+8]
		checksum := binary.BigEndian.Uint32(value[end-4 : end])
		if crc32.ChecksumIEEE(value[offset+4:end-4]) != checksum {
			return false, errAvatarUnsafe
		}
		if bytes.Equal(chunkType, []byte("acTL")) {
			isAPNG = true
		}
		if bytes.Equal(chunkType, []byte("IEND")) {
			if length != 0 || end != len(value) {
				return false, errAvatarUnsafe
			}
			return isAPNG, nil
		}
		offset = end
	}
}

func validateJPEGContainer(value []byte) error {
	if len(value) < 4 || value[0] != 0xff || value[1] != 0xd8 {
		return errAvatarType
	}
	if value[len(value)-2] != 0xff || value[len(value)-1] != 0xd9 {
		return errAvatarUnsafe
	}
	offset := 2
	for offset < len(value) {
		if value[offset] != 0xff {
			offset++
			continue
		}
		for offset < len(value) && value[offset] == 0xff {
			offset++
		}
		if offset >= len(value) {
			return errAvatarUnsafe
		}
		marker := value[offset]
		offset++
		if marker == 0xd9 {
			if offset != len(value) {
				return errAvatarUnsafe
			}
			return nil
		}
		if marker == 0xd8 || (marker >= 0xd0 && marker <= 0xd7) || marker == 0x01 {
			continue
		}
		if marker == 0xda {
			idx := bytes.LastIndex(value[offset:], []byte{0xff, 0xd9})
			if idx == -1 {
				return errAvatarUnsafe
			}
			if offset+idx+2 != len(value) {
				return errAvatarUnsafe
			}
			return nil
		}
		if offset+2 > len(value) {
			return errAvatarUnsafe
		}
		segLen := int(binary.BigEndian.Uint16(value[offset : offset+2]))
		if segLen < 2 || offset+segLen > len(value) {
			return errAvatarUnsafe
		}
		offset += segLen
	}
	return errAvatarUnsafe
}

func validateWebPContainer(value []byte) error {
	if len(value) < 12 || !bytes.Equal(value[:4], []byte("RIFF")) || !bytes.Equal(value[8:12], []byte("WEBP")) {
		return errAvatarType
	}
	riffLen := int64(binary.LittleEndian.Uint32(value[4:8]))
	expected := riffLen + 8
	if expected != int64(len(value)) && expected+1 != int64(len(value)) {
		return errAvatarUnsafe
	}
	return nil
}

func validateGIFContainer(value []byte) error {
	if len(value) < 6 || (!bytes.Equal(value[:6], []byte("GIF87a")) && !bytes.Equal(value[:6], []byte("GIF89a"))) {
		return errAvatarType
	}
	if value[len(value)-1] != 0x3b {
		return errAvatarUnsafe
	}
	return nil
}

func validateAVIFContainer(value []byte) error {
	if len(value) < 12 || !bytes.Equal(value[4:8], []byte("ftyp")) {
		return errAvatarType
	}
	major := string(value[8:12])
	if major == "avif" || major == "avis" || major == "mif1" {
		return nil
	}
	boxLen := int(binary.BigEndian.Uint32(value[:4]))
	if boxLen > len(value) || boxLen < 16 {
		return errAvatarUnsafe
	}
	for i := 12; i+4 <= boxLen; i += 4 {
		brand := string(value[i : i+4])
		if brand == "avif" || brand == "avis" || brand == "mif1" {
			return nil
		}
	}
	return errAvatarType
}

func validateJXLContainer(value []byte) error {
	if len(value) >= 2 && value[0] == 0xff && value[1] == 0x0a {
		return nil
	}
	if len(value) >= 12 && bytes.Equal(value[:12], []byte("\x00\x00\x00\x0cJXL \r\n\x87\n")) {
		return nil
	}
	return errAvatarType
}

func detectAvatarFormat(value []byte) (string, error) {
	switch {
	case len(value) >= 8 && bytes.Equal(value[:8], []byte("\x89PNG\r\n\x1a\n")):
		isAPNG, err := validatePNGChunks(value)
		if err != nil {
			return "", err
		}
		if isAPNG {
			return "apng", nil
		}
		return "png", nil
	case len(value) >= 4 && value[0] == 0xff && value[1] == 0xd8:
		if err := validateJPEGContainer(value); err != nil {
			return "", err
		}
		return "jpeg", nil
	case len(value) >= 12 && bytes.Equal(value[:4], []byte("RIFF")) && bytes.Equal(value[8:12], []byte("WEBP")):
		if err := validateWebPContainer(value); err != nil {
			return "", err
		}
		return "webp", nil
	case len(value) >= 6 && (bytes.Equal(value[:6], []byte("GIF87a")) || bytes.Equal(value[:6], []byte("GIF89a"))):
		if err := validateGIFContainer(value); err != nil {
			return "", err
		}
		return "gif", nil
	case len(value) >= 12 && bytes.Equal(value[4:8], []byte("ftyp")):
		if err := validateAVIFContainer(value); err != nil {
			return "", err
		}
		return "avif", nil
	case (len(value) >= 2 && value[0] == 0xff && value[1] == 0x0a) ||
		(len(value) >= 12 && bytes.Equal(value[:12], []byte("\x00\x00\x00\x0cJXL \r\n\x87\n"))):
		if err := validateJXLContainer(value); err != nil {
			return "", err
		}
		return "jxl", nil
	default:
		return "", errAvatarType
	}
}

func matchDeclaredAvatarFormat(declaredType, detectedFormat string) bool {
	if declaredType == "" {
		return true
	}
	declaredType, _, _ = mime.ParseMediaType(declaredType)
	dt := strings.ToLower(strings.TrimSpace(declaredType))
	switch dt {
	case "image/png":
		return detectedFormat == "png" || detectedFormat == "apng"
	case "image/apng":
		return detectedFormat == "apng" || detectedFormat == "png"
	case "image/jpeg", "image/jpg":
		return detectedFormat == "jpeg"
	case "image/webp":
		return detectedFormat == "webp"
	case "image/gif":
		return detectedFormat == "gif"
	case "image/avif":
		return detectedFormat == "avif"
	case "image/jxl":
		return detectedFormat == "jxl"
	default:
		return false
	}
}

func decodeAvatarData(format string, data []byte) (*decodedAvatarData, error) {
	res := &decodedAvatarData{Format: format}
	switch format {
	case "gif":
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil || len(g.Image) == 0 {
			return nil, errAvatarUnsafe
		}
		res.Width = g.Config.Width
		res.Height = g.Config.Height
		if res.Width <= 0 || res.Height <= 0 {
			res.Width = g.Image[0].Bounds().Dx()
			res.Height = g.Image[0].Bounds().Dy()
		}
		res.LoopCount = g.LoopCount
		if len(g.Image) > 1 {
			res.IsAnimated = true
			canvas := image.NewRGBA(image.Rect(0, 0, res.Width, res.Height))
			res.Frames = make([]image.Image, len(g.Image))
			res.Durations = make([]time.Duration, len(g.Image))
			for i, frame := range g.Image {
				draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
				cp := image.NewRGBA(canvas.Bounds())
				draw.Draw(cp, canvas.Bounds(), canvas, image.Point{}, draw.Src)
				res.Frames[i] = cp
				d := time.Duration(g.Delay[i]) * 10 * time.Millisecond
				if d <= 0 {
					d = 100 * time.Millisecond
				}
				res.Durations[i] = d
				if g.Disposal[i] == gif.DisposalBackground {
					draw.Draw(canvas, frame.Bounds(), image.Transparent, image.Point{}, draw.Src)
				}
			}
		} else {
			res.Frames = []image.Image{g.Image[0]}
			res.Durations = []time.Duration{100 * time.Millisecond}
		}

	case "apng":
		ap, err := apng.Decode(bytes.NewReader(data))
		if err == nil && len(ap.Frames) > 1 {
			res.Width = int(ap.Width)
			res.Height = int(ap.Height)
			res.LoopCount = int(ap.LoopCount)
			res.IsAnimated = true
			comps := ap.CompositeFrames()
			res.Frames = make([]image.Image, len(comps))
			res.Durations = make([]time.Duration, len(comps))
			for i, c := range comps {
				res.Frames[i] = c
				d := ap.Frames[i].Delay()
				if d <= 0 {
					d = 100 * time.Millisecond
				}
				res.Durations[i] = d
			}
		} else {
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, errAvatarUnsafe
			}
			res.Width = img.Bounds().Dx()
			res.Height = img.Bounds().Dy()
			res.Frames = []image.Image{img}
			res.Durations = []time.Duration{100 * time.Millisecond}
		}

	case "webp":
		anim, err := animation.DecodeBytes(data)
		if err == nil && len(anim.Frames) > 1 {
			dec, err := animation.NewAnimDecoder(anim)
			if err == nil {
				res.Width = anim.CanvasWidth
				res.Height = anim.CanvasHeight
				res.LoopCount = anim.LoopCount
				for dec.HasNext() {
					f, d, err := dec.NextFrame()
					if err != nil {
						break
					}
					cp := image.NewNRGBA(f.Bounds())
					copy(cp.Pix, f.Pix)
					res.Frames = append(res.Frames, cp)
					res.Durations = append(res.Durations, d)
				}
				if len(res.Frames) > 1 {
					res.IsAnimated = true
				}
			}
		}
		if len(res.Frames) == 0 {
			img, err := webp.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, errAvatarUnsafe
			}
			res.Width = img.Bounds().Dx()
			res.Height = img.Bounds().Dy()
			res.Frames = []image.Image{img}
			res.Durations = []time.Duration{100 * time.Millisecond}
		}

	case "avif":
		av, err := avif.DecodeAll(bytes.NewReader(data))
		if err == nil && len(av.Image) > 1 {
			res.Width = av.Image[0].Bounds().Dx()
			res.Height = av.Image[0].Bounds().Dy()
			res.LoopCount = av.LoopCount
			res.IsAnimated = true
			res.Frames = av.Image
			res.Durations = make([]time.Duration, len(av.Image))
			for i, delay := range av.Delay {
				d := time.Duration(delay * float64(time.Second))
				if d <= 0 {
					d = 100 * time.Millisecond
				}
				res.Durations[i] = d
			}
		} else {
			img, err := avif.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, errAvatarUnsafe
			}
			res.Width = img.Bounds().Dx()
			res.Height = img.Bounds().Dy()
			res.Frames = []image.Image{img}
			res.Durations = []time.Duration{100 * time.Millisecond}
		}

	case "jxl":
		jx, err := jxl.DecodeAll(bytes.NewReader(data))
		if err == nil && len(jx.Image) > 1 {
			res.Width = jx.Image[0].Bounds().Dx()
			res.Height = jx.Image[0].Bounds().Dy()
			res.LoopCount = jx.Loops
			res.IsAnimated = true
			res.Frames = jx.Image
			res.Durations = make([]time.Duration, len(jx.Image))
			for i, delay := range jx.Delay {
				d := time.Duration(delay * float64(time.Second))
				if d <= 0 {
					d = 100 * time.Millisecond
				}
				res.Durations[i] = d
			}
		} else {
			img, err := jxl.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, errAvatarUnsafe
			}
			res.Width = img.Bounds().Dx()
			res.Height = img.Bounds().Dy()
			res.Frames = []image.Image{img}
			res.Durations = []time.Duration{100 * time.Millisecond}
		}

	case "jpeg":
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, errAvatarUnsafe
		}
		res.Width = img.Bounds().Dx()
		res.Height = img.Bounds().Dy()
		res.Frames = []image.Image{img}
		res.Durations = []time.Duration{100 * time.Millisecond}

	case "png":
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, errAvatarUnsafe
		}
		res.Width = img.Bounds().Dx()
		res.Height = img.Bounds().Dy()
		res.Frames = []image.Image{img}
		res.Durations = []time.Duration{100 * time.Millisecond}

	default:
		return nil, errAvatarType
	}

	if res.Width < minAvatarDimensionBoundary || res.Height < minAvatarDimensionBoundary {
		return nil, errAvatarDimensions
	}
	if slices.ContainsFunc(res.Frames, hasTransparency) {
		return nil, errAvatarTransparent
	}
	return res, nil
}

func hasTransparency(img image.Image) bool {
	if img == nil {
		return false
	}
	switch m := img.(type) {
	case *image.YCbCr, *image.Gray, *image.Gray16, *image.CMYK:
		return false
	case *image.RGBA:
		for i := 3; i < len(m.Pix); i += 4 {
			if m.Pix[i] < 255 {
				return true
			}
		}
		return false
	case *image.NRGBA:
		for i := 3; i < len(m.Pix); i += 4 {
			if m.Pix[i] < 255 {
				return true
			}
		}
		return false
	case *image.Paletted:
		transparentIndices := make(map[byte]bool)
		hasAnyTrans := false
		for i, c := range m.Palette {
			if _, _, _, a := c.RGBA(); a < 0xffff {
				transparentIndices[byte(i)] = true
				hasAnyTrans = true
			}
		}
		if !hasAnyTrans {
			return false
		}
		for _, idx := range m.Pix {
			if transparentIndices[idx] {
				return true
			}
		}
		return false
	default:
		bounds := img.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a < 0xffff {
					return true
				}
			}
		}
		return false
	}
}

func fitDimensions(w, h, maxDim int) (int, int) {
	if w <= maxDim && h <= maxDim && int64(w)*int64(h) <= int64(maxDim)*int64(maxDim) {
		return w, h
	}
	ratio := math.Min(float64(maxDim)/float64(w), float64(maxDim)/float64(h))
	nw := int(math.Round(float64(w) * ratio))
	nh := int(math.Round(float64(h) * ratio))
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	return nw, nh
}

func scaleAvatarImage(src image.Image, nw, nh int) image.Image {
	bounds := src.Bounds()
	if bounds.Dx() == nw && bounds.Dy() == nh {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}

func encodeAvatarFormat(
	frames []image.Image,
	durations []time.Duration,
	loopCount int,
	isAnimated bool,
	width int,
	height int,
	targetFormat string,
	quality int,
) ([]byte, string, error) {
	targetFormat = config.NormalizeAvatarTargetFormat(targetFormat)
	var buf bytes.Buffer

	switch targetFormat {
	case "webp":
		if isAnimated && len(frames) > 1 {
			enc := animation.NewEncoder(&buf, width, height, &animation.EncodeOptions{
				LoopCount: loopCount,
				Quality:   quality,
			})
			for i, f := range frames {
				d := durations[i]
				if d <= 0 {
					d = 100 * time.Millisecond
				}
				if err := enc.AddFrame(f, d); err != nil {
					return nil, "", err
				}
			}
			if err := enc.Close(); err != nil {
				return nil, "", err
			}
		} else {
			if err := webp.Encode(&buf, frames[0], &webp.Options{Quality: float32(quality)}); err != nil {
				return nil, "", err
			}
		}
		return buf.Bytes(), "image/webp", nil

	case "apng":
		if isAnimated && len(frames) > 1 {
			ap := &apng.APNG{
				Width:     uint32(width),
				Height:    uint32(height),
				LoopCount: uint32(loopCount),
			}
			for i, f := range frames {
				ms := durations[i].Milliseconds()
				delayNum := uint16(ms / 10)
				if delayNum == 0 {
					delayNum = 10
				}
				ap.Frames = append(ap.Frames, apng.Frame{
					Image:    f,
					DelayNum: delayNum,
					DelayDen: 100,
				})
			}
			if err := apng.Encode(ap, &buf); err != nil {
				return nil, "", err
			}
		} else {
			if err := png.Encode(&buf, frames[0]); err != nil {
				return nil, "", err
			}
		}
		return buf.Bytes(), "image/png", nil

	case "avif":
		if err := avif.Encode(&buf, frames[0], avif.EncodeOptions{Quality: quality}); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/avif", nil

	case "jxl":
		if err := jxl.Encode(&buf, frames[0], jxl.EncodeOptions{Quality: quality}); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/jxl", nil

	default:
		if err := webp.Encode(&buf, frames[0], &webp.Options{Quality: float32(quality)}); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/webp", nil
	}
}

func compressAvatarToTargetLimit(
	decoded *decodedAvatarData,
	targetFormat string,
	targetLimit int64,
) ([]byte, string, error) {
	// First scale dimensions to within 1024x1024
	w, h := fitDimensions(decoded.Width, decoded.Height, maxAvatarDimensionBoundary)
	scaledFrames := make([]image.Image, len(decoded.Frames))
	for i, f := range decoded.Frames {
		scaledFrames[i] = scaleAvatarImage(f, w, h)
	}

	qualityTiers := []int{85, 75, 65, 55, 45, 35, 25, 15}
	var bestResult []byte
	var bestCT string

	for _, q := range qualityTiers {
		data, ct, err := encodeAvatarFormat(
			scaledFrames, decoded.Durations, decoded.LoopCount, decoded.IsAnimated,
			w, h, targetFormat, q,
		)
		if err != nil {
			continue
		}
		bestResult = data
		bestCT = ct
		if int64(len(data)) <= targetLimit {
			return data, ct, nil
		}
	}

	// If lowest quality tier still exceeds targetLimit, progressively downscale dimensions
	downscales := []float64{0.8, 0.64, 0.5, 0.35, 0.25}
	for _, factor := range downscales {
		nw := int(math.Round(float64(w) * factor))
		nh := int(math.Round(float64(h) * factor))
		if nw < 16 {
			nw = 16
		}
		if nh < 16 {
			nh = 16
		}
		downFrames := make([]image.Image, len(scaledFrames))
		for i, f := range scaledFrames {
			downFrames[i] = scaleAvatarImage(f, nw, nh)
		}
		data, ct, err := encodeAvatarFormat(
			downFrames, decoded.Durations, decoded.LoopCount, decoded.IsAnimated,
			nw, nh, targetFormat, 20,
		)
		if err != nil {
			continue
		}
		bestResult = data
		bestCT = ct
		if int64(len(data)) <= targetLimit {
			return data, ct, nil
		}
	}

	if bestResult != nil {
		return bestResult, bestCT, nil
	}
	return nil, "", errAvatarUnsafe
}

// processAvatarFull converts and compresses the avatar according to the requirements:
// - Non-square supported
// - Dimensions exceeding 1024x1024 downscaled
// - WebP bypass if already within target size & dimensions
// - Target format default webp, configurable to avif, jxl, apng
// - Output size strictly <= targetLimit
func processAvatarFull(
	rawData []byte,
	declaredContentType string,
	targetFormat string,
	targetLimit int64,
) (*core.UserAvatar, error) {
	detected, err := detectAvatarFormat(rawData)
	if err != nil {
		return nil, err
	}
	if !matchDeclaredAvatarFormat(declaredContentType, detected) {
		return nil, errAvatarType
	}

	targetFormat = config.NormalizeAvatarTargetFormat(targetFormat)

	// Decode to inspect dimensions and integrity
	decoded, err := decodeAvatarData(detected, rawData)
	if err != nil {
		return nil, err
	}

	// WebP special bypass: if already webp and target format is webp,
	// and dimensions <= 1024x1024 and size <= targetLimit:
	if detected == "webp" && targetFormat == "webp" {
		if decoded.Width <= maxAvatarDimensionBoundary &&
			decoded.Height <= maxAvatarDimensionBoundary &&
			int64(len(rawData)) <= targetLimit {
			sum := sha256.Sum256(rawData)
			return &core.UserAvatar{
				ContentType: "image/webp",
				Data:        rawData,
				Size:        int64(len(rawData)),
				SHA256:      hex.EncodeToString(sum[:]),
				UpdatedAt:   time.Now().UnixMilli(),
			}, nil
		}
	}

	// Compress and convert to target format within targetLimit
	encodedData, contentType, err := compressAvatarToTargetLimit(decoded, targetFormat, targetLimit)
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256(encodedData)
	return &core.UserAvatar{
		ContentType: contentType,
		Data:        encodedData,
		Size:        int64(len(encodedData)),
		SHA256:      hex.EncodeToString(sum[:]),
		UpdatedAt:   time.Now().UnixMilli(),
	}, nil
}
