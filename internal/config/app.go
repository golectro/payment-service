package config

import (
	"github.com/golectro/payment-service/internal/delivery/grpc/client"
	"github.com/golectro/payment-service/internal/delivery/http"
	"github.com/golectro/payment-service/internal/delivery/http/middleware"
	"github.com/golectro/payment-service/internal/delivery/http/route"
	"github.com/golectro/payment-service/internal/repository"
	"github.com/golectro/payment-service/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB          *gorm.DB
	Mongo       *mongo.Database
	App         *gin.Engine
	Redis       *redis.Client
	Log         *logrus.Logger
	Validate    *validator.Validate
	Viper       *viper.Viper
	GRPCClient  *grpc.ClientConn
	KafkaWriter *kafka.Writer
}

func Bootstrap(config *BootstrapConfig) {
	orderClient := client.NewOrderClient(config.Log, config.Viper)

	invoiceRepository := repository.NewInvoiceRepository(config.Log)

	paymentUseCase := usecase.NewPaymentUsecase(config.DB, config.Log, config.Validate, config.Viper, invoiceRepository)

	paymentController := http.NewPaymentController(config.Log, config.Viper, paymentUseCase, config.KafkaWriter, orderClient)

	authMiddleware := middleware.NewAuth(config.Viper)

	routeConfig := route.RouteConfig{
		App:               config.App,
		AuthMiddleware:    authMiddleware,
		Viper:             config.Viper,
		PaymentController: paymentController,
	}
	routeConfig.Setup()
}
