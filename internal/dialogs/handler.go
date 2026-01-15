package dialogs

import (
	"PrintReactor/internal/queue"
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Handler manages file and folder selection dialogs
type Handler struct {
	ctx          context.Context
	queueService *queue.Service
}

// NewHandler creates a new dialog handler
func NewHandler(queueService *queue.Service) *Handler {
	return &Handler{
		queueService: queueService,
	}
}

// SetContext sets the Wails runtime context
func (h *Handler) SetContext(ctx context.Context) {
	h.ctx = ctx
}

// OpenFileDialog opens a native file picker dialog and adds selected files to the queue
func (h *Handler) OpenFileDialog() ([]queue.FileItem, error) {
	files, err := runtime.OpenMultipleFilesDialog(h.ctx, runtime.OpenDialogOptions{
		Title: "Select Files to Print",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "All Supported Files",
				Pattern:     "*.pdf;*.docx;*.doc;*.xlsx;*.xls;*.pptx;*.ppt;*.txt;*.rtf;*.jpg;*.jpeg;*.png;*.bmp;*.gif;*.tiff;*.tif",
			},
			{
				DisplayName: "PDF Documents",
				Pattern:     "*.pdf",
			},
			{
				DisplayName: "Word Documents",
				Pattern:     "*.docx;*.doc",
			},
			{
				DisplayName: "Excel Documents",
				Pattern:     "*.xlsx;*.xls",
			},
			{
				DisplayName: "PowerPoint Documents",
				Pattern:     "*.pptx;*.ppt",
			},
			{
				DisplayName: "Images",
				Pattern:     "*.jpg;*.jpeg;*.png;*.bmp;*.gif;*.tiff;*.tif",
			},
			{
				DisplayName: "Text Files",
				Pattern:     "*.txt;*.rtf",
			},
			{
				DisplayName: "All Files",
				Pattern:     "*.*",
			},
		},
	})

	if err != nil {
		return nil, err
	}

	if len(files) == 0 {
		return []queue.FileItem{}, nil
	}

	return h.queueService.AddItems(files)
}

// OpenFolderDialog opens a native folder picker dialog and adds all supported files from the folder to the queue
func (h *Handler) OpenFolderDialog() ([]queue.FileItem, error) {
	folder, err := runtime.OpenDirectoryDialog(h.ctx, runtime.OpenDialogOptions{
		Title: "Select Folder to Add",
	})

	if err != nil {
		return nil, err
	}

	if folder == "" {
		return []queue.FileItem{}, nil
	}

	return h.queueService.AddItems([]string{folder})
}
