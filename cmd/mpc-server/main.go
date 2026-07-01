package main

import (
	"fmt"
	"log"
	"net"

	"github.com/coinbase/cb-mpc-go/internal/mpcpb"
	"github.com/coinbase/cb-mpc-go/internal/server/config"
	"github.com/coinbase/cb-mpc-go/internal/server/controller"
	"github.com/coinbase/cb-mpc-go/internal/server/repo"
	"github.com/coinbase/cb-mpc-go/internal/server/service"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	// 1. Load config settings
	cfg := config.LoadConfig()

	log.Printf("[Server main] Connecting to database using DSN: %s", cfg.MysqlDSN)

	// 2. Initialize Database Repository
	dbRepo, err := repo.NewMysqlKeyRepository(cfg.MysqlDSN)
	if err != nil {
		log.Fatalf("Lỗi kết nối cơ sở dữ liệu: %v", err)
	}
	defer dbRepo.Close()

	// 3. Initialize Service Layer
	mpcService := service.NewMpcService(dbRepo, cfg)

	if err := mpcService.InitializeBackupLeaves(); err != nil {
		log.Fatalf("Lỗi khởi tạo backup leaves: %v", err)
	}

	// 4. Initialize Controller (gRPC Handler)
	mpcController := controller.NewMpcGrpcController(mpcService)

	// 5. Listen on TCP port
	addr := fmt.Sprintf(":%s", cfg.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Lỗi lắng nghe cổng TCP %s: %v", cfg.Port, err)
	}

	// 6. Initialize gRPC Server
	grpcServer := grpc.NewServer()
	
	// Register MPC Server implementation
	mpcpb.RegisterMPCServiceServer(grpcServer, mpcController)

	// 7. Start REST API (Gin) if enabled
	if cfg.EnableRESTAPI {
		go func() {
			restController := controller.NewMpcRestController(mpcService)
			r := gin.Default()
			r.POST("/create-wallet", restController.CreateWallet)
			r.POST("/transaction", restController.Transaction)
			r.POST("/assign-cosigner", restController.AssignCoSigner)
			r.POST("/recover", restController.RecoverWallet)
			r.POST("/hd/create-wallet", restController.CreateHDWallet)
			r.POST("/hd/derive", restController.DeriveHDWallet)
			r.POST("/hd/transaction", restController.SignHDTransaction)

			restAddr := fmt.Sprintf(":%s", cfg.RESTPort)
			log.Printf("REST API Server đang chạy tại cổng %s...", restAddr)
			if err := r.Run(restAddr); err != nil {
				log.Fatalf("Lỗi khởi chạy Gin Server: %v", err)
			}
		}()
	}

	log.Printf("gRPC Server (MPC Co-signer) đang chạy tại cổng %s...", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Lỗi khởi chạy gRPC server: %v", err)
	}
}
