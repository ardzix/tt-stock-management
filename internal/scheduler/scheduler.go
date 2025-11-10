package scheduler

// import (
// 	"StockManagementServer/internal/config"
// 	"StockManagementServer/internal/features/vessel"
// 	"StockManagementServer/pkg/helper"
// )

// func Register() error {
// 	config.InitScheduler()
// 	cronScheduler, err := config.GetScheduler()
// 	if err != nil {
// 		return err
// 	}

// 	// sync tracking
// 	_, err = cronScheduler.Every(1).Minutes().Do(
// 		vessel.NewVesselService().SyncTracking,
// 	)
// 	if err != nil {
// 		helper.Exception(err)
// 		return err
// 	}

// 	cronScheduler.StartAsync()
// 	return nil
// }
