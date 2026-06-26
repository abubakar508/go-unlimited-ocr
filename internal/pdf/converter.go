package pdf

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/unidoc/unipdf/v3/model"
	"github.com/unidoc/unipdf/v3/render"
)

func ConvertToImages(pdfPath, outDir string, dpi int) ([]string, error) {
	f, err := os.Open(pdfPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	pdfReader, err := model.NewPdfReader(f)
	if err != nil {
		return nil, err
	}

	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		return nil, err
	}

	device := render.NewImageDevice()
	
	var images []string
	for i := 1; i <= numPages; i++ {
		page, err := pdfReader.GetPage(i)
		if err != nil {
			return nil, err
		}

		img, err := device.Render(page)
		if err != nil {
			return nil, err
		}

		outPath := filepath.Join(outDir, fmt.Sprintf("page_%03d.png", i))
		outF, err := os.Create(outPath)
		if err != nil {
			return nil, err
		}

		err = png.Encode(outF, img)
		outF.Close()
		if err != nil {
			return nil, err
		}

		images = append(images, outPath)
	}

	return images, nil
}
