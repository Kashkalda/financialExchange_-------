package matching

import(
	"errors"
)

var(
	ErrSymbo = errors.New("СДелка не может быть осуществлена в связи с несовпадением валют")
	ErrInactiveOrder = errors.New("Заказы уже завершены")
	ErrPriceNotCrossed = errors.New("Сделка не может быть осуществлена в связи с несовпадением цен")
	ErrNothingToFill = errors.New("Remaining слишком мал для совершения сделки")
)