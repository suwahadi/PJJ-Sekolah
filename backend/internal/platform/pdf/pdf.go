package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"strconv"
)

type Orientation int

const (
	Portrait Orientation = iota
	Landscape
)

type Align int

const (
	Left Align = iota
	Center
	Right
)

const (
	a4Short       = 595.28
	a4Long        = 841.89
	defaultMargin = 36.0
	lineFactor    = 1.35
)

type picture struct {
	data       []byte
	width      int
	height     int
	colorSpace string
}

type Document struct {
	width  float64
	height float64
	margin float64
	pages  []*bytes.Buffer
	page   *bytes.Buffer
	images []picture
	cursor float64
	footer string
}

func New(orientation Orientation) *Document {
	d := &Document{width: a4Short, height: a4Long, margin: defaultMargin}
	if orientation == Landscape {
		d.width, d.height = a4Long, a4Short
	}
	d.AddPage()
	return d
}

func (d *Document) Margin() float64 { return d.margin }

func (d *Document) ContentWidth() float64 { return d.width - 2*d.margin }

func (d *Document) Y() float64 { return d.cursor }

func (d *Document) SetY(y float64) { d.cursor = y }

func (d *Document) Move(dy float64) { d.cursor += dy }

func (d *Document) SetFooter(text string) { d.footer = text }

func (d *Document) AddPage() {
	d.page = &bytes.Buffer{}
	d.pages = append(d.pages, d.page)
	d.cursor = d.margin
}

func (d *Document) ensure(height float64) bool {
	if d.cursor+height <= d.height-d.margin {
		return false
	}
	d.AddPage()
	return true
}

func (d *Document) TextWidth(s string, size float64, bold bool) float64 {
	total := 0
	for _, b := range encode(s) {
		total += glyphWidth(b, bold)
	}
	return float64(total) * size / 1000
}

func (d *Document) Fit(s string, size float64, bold bool, width float64) string {
	if d.TextWidth(s, size, bold) <= width {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		candidate := string(runes) + "…"
		if d.TextWidth(candidate, size, bold) <= width {
			return candidate
		}
	}
	return ""
}

func escape(raw []byte) []byte {
	out := make([]byte, 0, len(raw)+4)
	for _, b := range raw {
		if b == '(' || b == ')' || b == '\\' {
			out = append(out, '\\')
		}
		out = append(out, b)
	}
	return out
}

func num(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func (d *Document) Text(x, y, size float64, bold bool, s string) {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(d.page, "BT /%s %s Tf %s %s Td (%s) Tj ET\n", font, num(size), num(x), num(d.height-y-size), escape(encode(s)))
}

func (d *Document) TextAligned(x, width, y, size float64, bold bool, align Align, s string) {
	switch align {
	case Center:
		x += (width - d.TextWidth(s, size, bold)) / 2
	case Right:
		x += width - d.TextWidth(s, size, bold)
	}
	d.Text(x, y, size, bold, s)
}

func (d *Document) Line(x1, y1, x2, y2, thickness float64) {
	fmt.Fprintf(d.page, "%s w %s %s m %s %s l S\n", num(thickness), num(x1), num(d.height-y1), num(x2), num(d.height-y2))
}

func (d *Document) Rect(x, y, width, height, thickness float64) {
	fmt.Fprintf(d.page, "%s w %s %s %s %s re S\n", num(thickness), num(x), num(d.height-y-height), num(width), num(height))
}

func (d *Document) Bottom() float64 { return d.height - d.margin }

func (d *Document) Paragraph(size float64, bold bool, align Align, s string) {
	height := size * lineFactor
	d.ensure(height)
	d.TextAligned(d.margin, d.ContentWidth(), d.cursor, size, bold, align, d.Fit(s, size, bold, d.ContentWidth()))
	d.cursor += height
}

func (d *Document) Image(data []byte, x, y, width float64) (float64, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	space := "DeviceRGB"
	switch cfg.ColorModel {
	case color.GrayModel:
		space = "DeviceGray"
	case color.CMYKModel:
		space = "DeviceCMYK"
	}
	d.images = append(d.images, picture{data: data, width: cfg.Width, height: cfg.Height, colorSpace: space})
	height := width * float64(cfg.Height) / float64(cfg.Width)
	fmt.Fprintf(d.page, "q %s 0 0 %s %s %s cm /Im%d Do Q\n", num(width), num(height), num(x), num(d.height-y-height), len(d.images))
	return height, nil
}

func ImageSize(data []byte) (image.Point, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return image.Point{}, err
	}
	return image.Point{X: cfg.Width, Y: cfg.Height}, nil
}

type writer struct {
	buf     bytes.Buffer
	offsets []int
}

func (w *writer) object(body func(*bytes.Buffer)) int {
	w.offsets = append(w.offsets, w.buf.Len())
	id := len(w.offsets)
	fmt.Fprintf(&w.buf, "%d 0 obj\n", id)
	body(&w.buf)
	w.buf.WriteString("\nendobj\n")
	return id
}

func (w *writer) stream(dict string, data []byte) int {
	return w.object(func(b *bytes.Buffer) {
		fmt.Fprintf(b, "<< %s /Length %d >>\nstream\n", dict, len(data))
		b.Write(data)
		b.WriteString("\nendstream")
	})
}

func deflate(data []byte) ([]byte, error) {
	var out bytes.Buffer
	zw := zlib.NewWriter(&out)
	if _, err := zw.Write(data); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (d *Document) drawFooters() {
	if d.footer == "" {
		return
	}
	total := len(d.pages)
	for i, page := range d.pages {
		d.page = page
		label := fmt.Sprintf("%s · %d/%d", d.footer, i+1, total)
		d.TextAligned(d.margin, d.ContentWidth(), d.height-d.margin/2-8, 8, false, Right, label)
	}
}

func (d *Document) Write(out io.Writer) error {
	d.drawFooters()
	w := &writer{}
	w.buf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	const catalogID, pagesID, regularID, boldID = 1, 2, 3, 4
	firstImage := 5
	firstPage := firstImage + len(d.images)
	w.object(func(b *bytes.Buffer) { fmt.Fprintf(b, "<< /Type /Catalog /Pages %d 0 R >>", pagesID) })
	w.object(func(b *bytes.Buffer) {
		fmt.Fprintf(b, "<< /Type /Pages /Count %d /Kids [", len(d.pages))
		for i := range d.pages {
			fmt.Fprintf(b, " %d 0 R", firstPage+2*i)
		}
		b.WriteString(" ] >>")
	})
	w.object(func(b *bytes.Buffer) {
		b.WriteString("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	})
	w.object(func(b *bytes.Buffer) {
		b.WriteString("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	})
	for _, img := range d.images {
		w.stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent 8 /Filter /DCTDecode",
			img.width, img.height, img.colorSpace), img.data)
	}
	var resources bytes.Buffer
	fmt.Fprintf(&resources, "<< /Font << /F1 %d 0 R /F2 %d 0 R >>", regularID, boldID)
	if len(d.images) > 0 {
		resources.WriteString(" /XObject <<")
		for i := range d.images {
			fmt.Fprintf(&resources, " /Im%d %d 0 R", i+1, firstImage+i)
		}
		resources.WriteString(" >>")
	}
	resources.WriteString(" >>")
	for i, page := range d.pages {
		content, err := deflate(page.Bytes())
		if err != nil {
			return err
		}
		contentID := firstPage + 2*i + 1
		w.object(func(b *bytes.Buffer) {
			fmt.Fprintf(b, "<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources %s /Contents %d 0 R >>",
				pagesID, num(d.width), num(d.height), resources.String(), contentID)
		})
		w.stream("/Filter /FlateDecode", content)
	}
	xref := w.buf.Len()
	fmt.Fprintf(&w.buf, "xref\n0 %d\n0000000000 65535 f \n", len(w.offsets)+1)
	for _, offset := range w.offsets {
		fmt.Fprintf(&w.buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&w.buf, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(w.offsets)+1, catalogID, xref)
	_, err := out.Write(w.buf.Bytes())
	return err
}
