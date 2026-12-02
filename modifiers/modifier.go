package modifiers

import(
	"financialExchange/enum"
	//"errors"

)
//обновляет объём заказа и его статус
func ModifierForOrder(sellerQuantity float64) func(enum.Order) enum.Order{
	return func(order enum.Order) enum.Order{
		//увеличивает объём заказа, на количество продданного товара
		order.Filled += sellerQuantity
		//проверяем, достиг ли объём необходимого количествва
		if order.Filled >= order.Quantity{
			//заказ завершён
			order.Status = enum.OrderStatusFilled
		} else {
			//заказ частично завершён
			order.Status = enum.OrderStatusPartiallyFilled
		}
		return order
	}
}

// func Mutate(valueSell, valueBuy *enum.Order) error {
// 	if valueSell.Symbo != valueBuy.Symbo {
// 		return errors.New("несовпадение валют заявок")
// 	}
// 	if !valueSell.IsActive() || !valueBuy.IsActive() {
// 		return errors.New("один из заказов уже неактивен")
// 	}
// 	if valueBuy.Price < valueSell.Price {
// 		return errors.New("цена покупки ниже цены продажи")
// 	}

// 	quantity := min(valueSell.Remaining(), valueBuy.Remaining())
// 	if quantity <= 0 {
// 		return errors.New("некорректный объём сделки")
// 	}

// 	valueSell.Fill(quantity)
// 	valueBuy.Fill(quantity)
// 	return nil
// }

func Mutate(Quantity float64) func(orderSell, orderBuy *enum.Order) error {
	return func(orderSell, orderBuy *enum.Order) error{
		orderSell.Filled += Quantity
		
		if orderSell.Filled >= orderSell.Quantity{
			orderSell.Status = enum.OrderStatusFilled
		} else {
			orderSell.Status = enum.OrderStatusPartiallyFilled
		}

		orderBuy.Filled += Quantity
		
		if orderBuy.Filled >= orderBuy.Quantity{
			orderBuy.Status = enum.OrderStatusFilled
		} else {
			orderBuy.Status = enum.OrderStatusPartiallyFilled
		}
		return nil
	}
}