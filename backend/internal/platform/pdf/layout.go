package pdf

type Letterhead struct {
	Logo  []byte
	Lines []string
}

type Column struct {
	Title string
	Width float64
	Align Align
}

const (
	letterheadLogoWidth = 56.0
	cellPadding         = 3.0
)

func (d *Document) DrawLetterhead(head Letterhead) {
	top := d.cursor
	textLeft := d.margin
	textWidth := d.ContentWidth()
	logoHeight := 0.0
	if len(head.Logo) > 0 {
		if height, err := d.Image(head.Logo, d.margin, top, letterheadLogoWidth); err == nil {
			logoHeight = height
			textLeft += letterheadLogoWidth + 8
			textWidth -= 2 * (letterheadLogoWidth + 8)
		}
	}
	y := top
	for i, line := range head.Lines {
		size, bold := 9.0, false
		if i == 0 {
			size, bold = 14, true
		}
		d.TextAligned(textLeft, textWidth, y, size, bold, Center, d.Fit(line, size, bold, textWidth))
		y += size * lineFactor
	}
	if top+logoHeight > y {
		y = top + logoHeight
	}
	y += 4
	d.Line(d.margin, y, d.margin+d.ContentWidth(), y, 1.5)
	d.Line(d.margin, y+2.5, d.margin+d.ContentWidth(), y+2.5, 0.5)
	d.cursor = y + 14
}

func (d *Document) KeyValues(size float64, labelWidth float64, pairs [][2]string) {
	height := size * lineFactor
	for _, pair := range pairs {
		d.ensure(height)
		d.Text(d.margin, d.cursor, size, false, d.Fit(pair[0], size, false, labelWidth))
		d.Text(d.margin+labelWidth, d.cursor, size, false, ": "+d.Fit(pair[1], size, false, d.ContentWidth()-labelWidth-8))
		d.cursor += height
	}
}

func (d *Document) scaled(columns []Column) []Column {
	total := 0.0
	for _, column := range columns {
		total += column.Width
	}
	out := make([]Column, len(columns))
	copy(out, columns)
	if total <= 0 {
		return out
	}
	factor := d.ContentWidth() / total
	for i := range out {
		out[i].Width *= factor
	}
	return out
}

func (d *Document) row(columns []Column, cells []string, size float64, bold bool) {
	height := size*lineFactor + 2*cellPadding
	x := d.margin
	right := d.margin + d.ContentWidth()
	d.Line(d.margin, d.cursor, right, d.cursor, 0.5)
	for i, column := range columns {
		text := ""
		if i < len(cells) {
			text = cells[i]
		}
		inner := column.Width - 2*cellPadding
		d.TextAligned(x+cellPadding, inner, d.cursor+cellPadding+1, size, bold, column.Align, d.Fit(text, size, bold, inner))
		d.Line(x, d.cursor, x, d.cursor+height, 0.5)
		x += column.Width
	}
	d.Line(right, d.cursor, right, d.cursor+height, 0.5)
	d.cursor += height
	d.Line(d.margin, d.cursor, right, d.cursor, 0.5)
}

func (d *Document) Table(columns []Column, rows [][]string, size float64) {
	columns = d.scaled(columns)
	titles := make([]string, len(columns))
	for i, column := range columns {
		titles[i] = column.Title
	}
	height := size*lineFactor + 2*cellPadding
	d.ensure(2 * height)
	d.row(columns, titles, size, true)
	for _, cells := range rows {
		if d.ensure(height) {
			d.row(columns, titles, size, true)
		}
		d.row(columns, cells, size, false)
	}
	d.cursor += 8
}

func (d *Document) Signature(place, title string, lines []string, size float64) {
	height := size * lineFactor
	d.ensure(height * float64(len(lines)+6))
	width := d.ContentWidth() / 3
	x := d.margin + d.ContentWidth() - width
	d.TextAligned(x, width, d.cursor, size, false, Center, place)
	d.cursor += height
	d.TextAligned(x, width, d.cursor, size, false, Center, title)
	d.cursor += height * 4
	for i, line := range lines {
		d.TextAligned(x, width, d.cursor, size, i == 0, Center, line)
		d.cursor += height
	}
}
