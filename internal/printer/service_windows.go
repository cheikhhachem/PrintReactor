//go:build windows

package printer

import (
	"github.com/godoes/printers"
)

func readPrinterNamesPlatform() ([]string, error) {
	return printers.ReadNames()
}

func getDefaultPrinterPlatform() (string, error) {
	return printers.GetDefault()
}

func setDefaultPrinterPlatform(printerName string) error {
	return printers.SetDefault(printerName)
}

func getPrinterFormsPlatform(printerName string) ([]PrinterFormInfo, error) {
	p, err := printers.Open(printerName)
	if err != nil {
		return nil, err
	}
	defer p.Close()

	forms, err := p.Forms()
	if err != nil {
		return nil, err
	}

	result := make([]PrinterFormInfo, len(forms))
	for i, f := range forms {
		result[i] = PrinterFormInfo{
			Flags: f.Flags,
			Name:  f.Name,
			Size: PrinterSize{
				Width:  f.Size.Width,
				Height: f.Size.Height,
			},
			ImageableArea: PrinterRect{
				Left:   f.ImageableArea.Left,
				Top:    f.ImageableArea.Top,
				Right:  f.ImageableArea.Right,
				Bottom: f.ImageableArea.Bottom,
			},
		}
	}
	return result, nil
}

func getPrinterJobsPlatform(printerName string) ([]PrinterJobInfo, error) {
	p, err := printers.Open(printerName)
	if err != nil {
		return nil, err
	}
	defer p.Close()

	jobs, err := p.Jobs()
	if err != nil {
		return nil, err
	}

	result := make([]PrinterJobInfo, len(jobs))
	for i, j := range jobs {
		result[i] = PrinterJobInfo{
			JobID:           j.JobID,
			UserMachineName: j.UserMachineName,
			UserName:        j.UserName,
			DocumentName:    j.DocumentName,
			DataType:        j.DataType,
			Status:          j.Status,
			StatusCode:      j.StatusCode,
			Priority:        j.Priority,
			Position:        j.Position,
			TotalPages:      j.TotalPages,
			PagesPrinted:    j.PagesPrinted,
			Submitted:       j.Submitted.Format("2006-01-02 15:04:05"),
		}
	}
	return result, nil
}

func addCustomPaperSizePlatform(printerName, paperName string, widthMM, heightMM, leftMM, topMM uint32) error {
	return printers.AddCustomPaperSize(printerName, paperName, widthMM, heightMM, leftMM, topMM)
}
