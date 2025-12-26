//go:generate go run $GOFILE "../../internal/query"
package main

import (
	"os"

	"gorm.io/gen"
)

func main() {
	path := "./internal/query"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	g := gen.NewGenerator(gen.Config{
		OutPath: path,
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
	})

	// Generate basic type-safe DAO API for struct
	g.ApplyBasic(
	//model.User{},
	//model.Profile{},
	//model.RefreshToken{},
	//model.Bank{},
	//model.BankCard{},
	//model.CasbinRule{},
	//model.Asset{},
	//model.Wallet{},
	//model.SubTransaction{},
	//model.MainTransaction{},
	//model.AssetPriceHistory{},
	//model.SilverChart{},
	//model.TreasurerOrder{},
	//model.DigitalSilverConfig{},
	//model.DigitalSilverOrder{},
	//model.Payment{},
	//model.PhysicalProduct{},
	//model.DeliverySchedule{},
	//model.Holiday{},
	//model.SilverPriceConfig{},
	//model.PhysicalOrder{},
	//model.PhysicalOrderItem{},
	//model.SilverPriceAlertConfig{},
	//model.PhysicalProductHistory{},
	//model.Province{},
	//model.City{},
	//model.Address{},
	//model.LimitedLogs{},
	//model.Shipper{},
	//model.Shipment{},
	//model.ContactSupport{},
	//model.ReconcileCashFlow{},
	//model.ReconciliationCheckStatus{},
	//model.ReconciliationAlertConfig{},
	//model.DiscountCode{},
	//model.WalletOperation{},
	)

	// Generate the code
	g.Execute()
}
