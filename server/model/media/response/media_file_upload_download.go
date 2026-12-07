package response

import "github.com/kumo-group/kmadmin/model/media"

type FileUploadAndDownloadResponse struct {
	File media.FileUploadAndDownload `json:"file"`
}
