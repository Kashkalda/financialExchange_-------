package main

import (
	"financialExchange/store"
	"financialExchange/enum"
	"financialExchange/modifiers"
	"financialExchange/matching"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
)

func main() {
	options := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, &options)
	logger := slog.New(handler)

	// currensies := store.NewStorage[string](5)
	// currensies.Add("BTC-RUB")
	// currensies.Add("ETH-RUB")
	// currensies.Add("USD-RUB")
	// currensies.Add("USD-RUB")

	// lenghtOfCurrensies := currensies.Lenght()
	// logger.Info("работа с валютами:", 
	//  slog.Int("количество уникальных комбинаций", lenghtOfCurrensies))

	// currensies.Has("ETH-RUB")
	// logger.Info("Проверка наличия элемента в хранилище:", 
	//  slog.Bool("наличие ETH-RUB", currensies.Has("ETH-RUB")))

	// currensies.Remove("ETH-RUB")
	// logger.Info("ETH-RUB удалена из хранилища")
	
	// logger.Info("работа с валютами:", 
	//  slog.Int("количество уникальных комбинаций", currensies.Lenght()))


	// traderStore := store.NewStore[uuid.UUID, float64](10)
	// traderID := uuid.New()

	// traderStore.Put(traderID, 50000.0004)
	// logger.Info("Добавлен новый трейдер в хранилище:",
	//  slog.String("UUID", traderID.String()),
	// slog.Float64("начальный баланс", 50000.0004))
	
	// if balance, ok := traderStore.Get(traderID); ok {
	// 	logger.Info("поиск в хранилище:",
	// 	slog.String("найден трейдер с UUID", traderID.String()),
	// 	slog.Float64("текущий баланс", balance))
	// }else{
	// 	logger.Info("элемент не найден в хранилище:",
	//  	slog.String("Проверьте UUID", traderID.String()))
	// }
	
	orderBook := store.NewStore[uuid.UUID, enum.Order](100)
	//создаём хранилище для сделок
	tradeBook := store.NewStore[uuid.UUID, enum.Trade](100)
	uuidOrder1 := uuid.New()
	uuidOrder2 := uuid.New()
	
	orderBuy := 	enum.Order{
								ID: uuidOrder1,
								TraderID: uuid.New(),
								Side: enum.SideBuy,
								Type: enum.OrderTypeLimit,
								Symbo: "USD",
								Price: 900.0,
								Quantity: 2.00,
								Filled: 0.00,
								Status: enum.OrderStatusFilled,
								CreatedAt: time.Now().UTC(),
								UpdatedAt: time.Now().UTC(),
								}

	orderSell := 	enum.Order{
								ID: uuidOrder2,
								TraderID: uuid.New(),
								Side: enum.SideSell,
								Type: enum.OrderTypeLimit,
								Symbo: "USD",
								Price: 1000.0,
								Quantity: 1.00,
								Filled: 0.00,
								Status: enum.OrderStatusNew,
								CreatedAt: time.Now().UTC(),
								UpdatedAt: time.Now().UTC(),
								}
	logger.Info("состояние заказов", "orderBuy", orderBuy, "orderSell", orderSell)

    orderBook.Put(uuidOrder1, orderBuy)
	orderBook.Put(uuidOrder2, orderSell)
	
	buyLowPriceID := uuid.New()
	sellHighPriceID := uuid.New()
	orderLowBuy := enum.Order{
								ID:       buyLowPriceID,
								TraderID: uuid.New(),
								Side:     enum.SideBuy,
								Type:     enum.OrderTypeLimit,
								Symbo:    "USD",
								Price:    900.0,
								Quantity: 2.0,
								Status:   enum.OrderStatusNew,
	}
	orderLogSell := enum.Order{
									ID:       sellHighPriceID,
									TraderID: uuid.New(),
									Side:     enum.SideSell,
									Type:     enum.OrderTypeLimit,
									Symbo:    "USD",
									Price:    1000.0,
									Quantity: 1.0,
									Status:   enum.OrderStatusNew,
	}

	orderBook.Put(buyLowPriceID, orderLowBuy)
	orderBook.Put(sellHighPriceID, orderLogSell)
	
	// logger.Info("сделка зарегестрирована",
	// 		slog.String("Type", orderBuy.Type.String()),
	// 		slog.Float64("Value", orderBuy.Price),
	// 		slog.Float64("Quantity", orderBuy.Quantity),
	// 		slog.String("Symbo", orderBuy.Symbo),
	// 		slog.String("TraderID", orderBuy.TraderID.String()),)


	// if orderBook.Delete(uuidOrder1) {
    //     logger.Info("заказ успешно удалён",
    //         slog.String("OrderID", uuidOrder1.String()),
    //     )
    // } else {
    //     logger.Info("Не удалось удалить заказ, так как он не был найден",
    //         slog.String("OrderID", uuidOrder1.String()),
    //     )
    // }


	// orderBook := store.NewIndexedStore[uuid.UUID, *enum.Order](100)
	
	// uuidOrder := uuid.New()

	// orderBuy := enum.Order{
	// 	ID:        uuidOrder,
	// 	TraderID:  uuid.New(),
	// 	Side:      enum.SideBuy,
	// 	Type:      enum.OrderTypeLimit,
	// 	Symbo:     "USD",
	// 	Price:     1000.0,
	// 	Quantity:  8.00,
	// 	Filled:    0.00,
	// 	Status:    enum.OrderStatusNew,
	// 	CreatedAt: time.Now().UTC(),
	// 	UpdatedAt: time.Now().UTC(),
	// }

	// orderBook.Put(uuidOrder, &orderBuy)

	// logger.Info("Заказ на покупку зарегистрирован в системе",
	// 	slog.String("OrderID", uuidOrder.String()),
	// 	slog.String("Type", orderBuy.Type.String()),
	// 	slog.Float64("TotalQuantity", orderBuy.Quantity),
	// )

	// sellOrders := []enum.Order{
	// 	{
	// 		ID:        uuid.New(),
	// 		TraderID:  uuid.New(),
	// 		Side:      enum.SideSell,
	// 		Type:      enum.OrderTypeLimit,
	// 		Symbo:     "USD",
	// 		Price:     1000.0,
	// 		Quantity:  2.00,
	// 		Filled:    0.00,
	// 		Status:    enum.OrderStatusNew,
	// 		CreatedAt: time.Now().UTC(),
	// 		UpdatedAt: time.Now().UTC(),
	// 	},
	// 	{
	// 		ID:        uuid.New(),
	// 		TraderID:  uuid.New(),
	// 		Side:      enum.SideSell,
	// 		Type:      enum.OrderTypeLimit,
	// 		Symbo:     "USD",
	// 		Price:     1000.0,
	// 		Quantity:  2.00,
	// 		Filled:    0.00,
	// 		Status:    enum.OrderStatusNew,
	// 		CreatedAt: time.Now().UTC(),
	// 		UpdatedAt: time.Now().UTC(),
	// 	},
	// 	{
	// 		ID:        uuid.New(),
	// 		TraderID:  uuid.New(),
	// 		Side:      enum.SideSell,
	// 		Type:      enum.OrderTypeLimit,
	// 		Symbo:     "USD",
	// 		Price:     1000.0,
	// 		Quantity:  2.00,
	// 		Filled:    0.00,
	// 		Status:    enum.OrderStatusNew,
	// 		CreatedAt: time.Now().UTC(),
	// 		UpdatedAt: time.Now().UTC(),
	// 	},
	// 	{
	// 		ID:        uuid.New(),
	// 		TraderID:  uuid.New(),
	// 		Side:      enum.SideSell,
	// 		Type:      enum.OrderTypeLimit,
	// 		Symbo:     "USD",
	// 		Price:     1000.0,
	// 		Quantity:  2.00,
	// 		Filled:    0.00,
	// 		Status:    enum.OrderStatusNew,
	// 		CreatedAt: time.Now().UTC(),
	// 		UpdatedAt: time.Now().UTC(),
	// 	},
	// }

	// for _, sellOrder := range sellOrders{
	// 	currentBuy, ok := orderBook.Get(uuidOrder)
	// 	if !ok{
	// 		logger.Info("Заказ на покупку не найден")
	// 		break
	// 	}

	// 	if !currentBuy.IsActive(){
	// 		logger.Info("заказ уже либо выполнен, либо отменён")
	// 	}

	// 	remainingQty := currentBuy.Remaining()

	// 	tradeQty := sellOrder.Quantity
	// 	if tradeQty > remainingQty {
	// 		tradeQty = remainingQty
	// 	}

	// 	trade := enum.Trade{
	// 		ID:          uuid.New(),
	// 		Symbol:      currentBuy.Symbo,
	// 		BuyOrderID:  currentBuy.ID,
	// 		SellOrderID: sellOrder.ID,
	// 		BuyerID:     currentBuy.TraderID,
	// 		SellerID:    sellOrder.TraderID,
	// 		Price:       currentBuy.Price,
	// 		Quantity:    tradeQty,
	// 		ExecutedAt:  time.Now().UTC(),
	// 	}

	// 	currentBuy.Filled += tradeQty
	// 	currentBuy.UpdatedAt = time.Now().UTC()

	// 	if currentBuy.Remaining() == 0 {
	// 		currentBuy.Status = enum.OrderStatusFilled
	// 	} else {
	// 		currentBuy.Status = enum.OrderStatusPartiallyFilled
	// 	}

	// 	orderBook.Put(uuidOrder, currentBuy)

	// 	logger.Info("Выполнена промежуточная сделка",
	// 		slog.String("TradeID", trade.ID.String()),
	// 		slog.Float64("TradeQuantity", trade.Quantity),
	// 		slog.Float64("FilledTotal", currentBuy.Filled),
	// 		slog.Float64("RemainingQuantity", currentBuy.Remaining()),
	// 		slog.String("CurrentStatus", currentBuy.Status.String()),
	// 	)
	// }

	// if finalBuy, ok := orderBook.Get(uuidOrder); ok {
	// 	logger.Info("Итоговое состояние заказа на покупку",
	// 		slog.String("OrderID", finalBuy.ID.String()),
	// 		slog.Float64("TotalQuantity", finalBuy.Quantity),
	// 		slog.Float64("Filled", finalBuy.Filled),
	// 		slog.Float64("Remaining", finalBuy.Remaining()),
	// 		slog.String("FinalStatus", finalBuy.Status.String()),
	// 	)
	// }



	fmt.Scanln()

	MatchOrders(orderBook, tradeBook, buyLowPriceID, sellHighPriceID, logger)

	MatchOrders(orderBook, tradeBook, uuid.New(), uuid.New(), logger)

	MatchOrders(orderBook, tradeBook, orderBuy.ID, orderSell.ID, logger)

	fmt.Scanln()
}

func MatchOrders(storage *store.Store[uuid.UUID, enum.Order], tradeStorage *store.Store[uuid.UUID, enum.Trade], buyID, sellID uuid.UUID, logger *slog.Logger){
	
	buyOrder, buyOk := storage.Get(buyID)
	sellOrder, sellOk := storage.Get(sellID)

	if !buyOk || !sellOk{
		logger.Error("Возникли ошибки с поиском заказов в хранилище")
		return
	}

	errCanMatch := matching.CanMatch(&sellOrder, &buyOrder)
	if errCanMatch != nil{
		logger.Error("Matching невозможен", "Error", errCanMatch)
		return
	}

	quantityTrade := min(buyOrder.Remaining(), sellOrder.Remaining())

	//создаём сделку
	trade := enum.Trade{
		ID:          uuid.New(),
		Symbol:      buyOrder.Symbo,
		BuyOrderID:  buyOrder.ID,
		SellOrderID: sellOrder.ID,
		BuyerID:     buyOrder.TraderID,
		SellerID:    sellOrder.TraderID,
		Price:       sellOrder.Price,
		Quantity:    quantityTrade,
		ExecutedAt:  time.Now().UTC(),
	}

	//сохраняем сделку в хранилище
	tradeStorage.Put(trade.ID, trade)

	//вычисляем общую стоимость сделки
	totalPrice := enum.RoundPrice(trade.Price * trade.Quantity)

	//логируем информацию о сделке
	logger.Info("Сделка создана и сохранена в хранилище",
		slog.String("tradeID", trade.ID.String()),
		slog.String("symbol", trade.Symbol),
		slog.Float64("price", trade.Price),
		slog.Float64("quantity", trade.Quantity),
		slog.Float64("totalPrice", totalPrice),
		slog.Any("trade", trade),
	)

	errUpdatePair := storage.UpdatePair(sellID, buyID, modifiers.Mutate(quantityTrade))

	if errUpdatePair != nil{
		logger.Error("Matching невозможен", "Error", errUpdatePair)
		return
	}

	updatedBuyOrder, _ := storage.Get(buyID)
	updatedSellOrder, _ := storage.Get(sellID)

	logger.Info("Заказы обновленны", "orderBuy", updatedBuyOrder, "orderSell", updatedSellOrder)

	logger.Info("Сделка завершенна успешно",
				slog.Float64("quantity", quantityTrade),
				slog.Any("orderBuy", updatedBuyOrder),
				slog.Any("orderSell", updatedSellOrder),
	)
}