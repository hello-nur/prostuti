package questionimports

import (
	"archive/zip"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

// readRows returns every row of a CSV file or of the first sheet of an Excel workbook.
func readRows(file *os.File, extension string) ([][]string, error) {
	if extension == "xlsx" {
		info, err := file.Stat()
		if err != nil {
			return nil, err
		}
		return readXLSX(file, info.Size())
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not read the CSV file: %w", err)
	}

	return rows, nil
}

var errNotWorkbook = errors.New("could not read the Excel file. Save it again as .xlsx or CSV UTF-8")

func readXLSX(r io.ReaderAt, size int64) ([][]string, error) {
	archive, err := zip.NewReader(r, size)
	if err != nil {
		return nil, errNotWorkbook
	}

	files := map[string]*zip.File{}
	var sheets []string
	for _, f := range archive.File {
		files[f.Name] = f
		if strings.HasPrefix(f.Name, "xl/worksheets/") && path.Ext(f.Name) == ".xml" {
			sheets = append(sheets, f.Name)
		}
	}
	if len(sheets) == 0 {
		return nil, errNotWorkbook
	}
	sort.Slice(sheets, func(i, j int) bool { return sheetNumber(sheets[i]) < sheetNumber(sheets[j]) })

	var shared []string
	if f, ok := files["xl/sharedStrings.xml"]; ok {
		var table struct {
			Items []richText `xml:"si"`
		}
		if err := decode(f, &table); err != nil {
			return nil, errNotWorkbook
		}
		for _, item := range table.Items {
			shared = append(shared, item.String())
		}
	}

	var sheet struct {
		Rows []struct {
			Cells []struct {
				Ref    string   `xml:"r,attr"`
				Type   string   `xml:"t,attr"`
				Value  string   `xml:"v"`
				Inline richText `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := decode(files[sheets[0]], &sheet); err != nil {
		return nil, errNotWorkbook
	}

	rows := make([][]string, 0, len(sheet.Rows))
	for _, row := range sheet.Rows {
		var record []string
		for i, cell := range row.Cells {
			column := columnIndex(cell.Ref, i)
			for len(record) <= column {
				record = append(record, "")
			}
			switch cell.Type {
			case "s":
				if n, err := strconv.Atoi(cell.Value); err == nil && n >= 0 && n < len(shared) {
					record[column] = shared[n]
				}
			case "inlineStr":
				record[column] = cell.Inline.String()
			default:
				record[column] = cell.Value
			}
		}
		rows = append(rows, record)
	}

	return rows, nil
}

// richText is a shared or inline string, which Excel may split into formatted runs.
type richText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (t richText) String() string {
	var b strings.Builder
	b.WriteString(t.Text)
	for _, run := range t.Runs {
		b.WriteString(run.Text)
	}

	return b.String()
}

func decode(f *zip.File, into any) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	return xml.NewDecoder(rc).Decode(into)
}

func sheetNumber(name string) int {
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path.Base(name), "sheet"), ".xml"))
	if err != nil {
		return 1 << 30
	}

	return n
}

// columnIndex turns a cell reference such as "C7" into 2. Cells without one follow the previous cell.
func columnIndex(ref string, fallback int) int {
	n := 0
	for _, c := range ref {
		if c < 'A' || c > 'Z' {
			break
		}
		n = n*26 + int(c-'A'+1)
	}
	if n == 0 {
		return fallback
	}

	return n - 1
}

// ReadRows reads every row of an uploaded CSV or .xlsx file, for other imports such as the schools list.
func ReadRows(file *os.File, extension string) ([][]string, error) {
	return readRows(file, extension)
}
