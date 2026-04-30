package job

import (
	"demo2/service"
	"time"
)

func StartSyncJob() {
	go func() {
		for {
			service.RebuildCache()
			time.Sleep(5 * time.Minute)
		}
	}()
}
