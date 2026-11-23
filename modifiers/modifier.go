package modifiers

import(
	"financialExchange/enum"
)
//обновляет объём заказа и его статус
func ModifierForOrder(sellerQuantity float64) func(*enum.Order) *enum.Order{
	return func(order *enum.Order) *enum.Order{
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