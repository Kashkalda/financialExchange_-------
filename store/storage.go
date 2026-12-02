package store

import (
	// "financialExchange/enum"
	// "github.com/google/uuid"

	"errors"
	"sync"
	// "financialExchange/enum"
)

//sync.Mutex полностью блокирует доступ и для чтения и для записи
//RWMutex позволяет многим потокам читать данные одновременно,
//но только одному потоку писать данные в данный момент времени

var(
	ErrSameKey = errors.New("нельзя использовать заказ сам с собой")
	ErrNotFound = errors.New("одно из значений не может быть получено из хранилища")
)

// общее зранилище данных ключ значение
type Store[K comparable, V any] struct {
	mutex sync.RWMutex
	items map[K]V
}

func NewStore[K comparable, V any](capaity int) *Store[K, V] {
	return &Store[K, V]{
		items: make(map[K]V, capaity),
	}
}

// обновление или добавление значения по ключу
func (store *Store[K, V]) Put(key K, value V) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.items[key] = value
}

//возвращает значение по ключу и true если ключ найден
func (store *Store[K, V]) Get(key K) (V, bool) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	value, ok := store.items[key]
	return value, ok
}

//удаляет ключ из хранилища и возвращает true если ключ был найден
func (store *Store[K, V]) Delete(key K) bool {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if _, ok := store.items[key]; !ok {
		return false
	}
	delete(store.items, key)
	return true
}

// func convertToOrder(value enum.Order) enum.Order{
// 	order := enum.Order{
// 		ID: value.ID,
// 		TraderID: value.ID,
// 		Side: value.Side,
// 		Type: value.Type,
// 		Symbo: value.Symbo,//AAPL
// 		Price: value.Price,//за единицу товара
// 		Quantity: value.Quantity,//желаемый обьём при совершении сделки
// 		Filled: value.Filled,//частично исполненный обьём по заказу
// 		Status: value.Status,
// 		CreatedAt: value.CreatedAt,
// 		UpdatedAt: value.UpdatedAt,
// 	}
// 	return order
// }

// func convertToOrder(value any) enum.Order {
// 	return value.(enum.Order)
// }

// находит значение по ключу и применяет к нему функцию modif,
// которая возвращает новое значение, которое будет записано в хранилище
func (store *Store[K, V]) Update(key K, modif func(V) V) (V, bool) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	value, ok := store.items[key]
	if !ok {
		var zero V
		return zero, false
	}

	UpdatedValue := modif(value)
	//после обновления, значение необходимо сохранить в само хранилище
	store.items[key] = UpdatedValue
	return UpdatedValue, true
}

func(store *Store[K, V]) UpdatePair(keySell, keyBuy K, mutate func(valueSell, valueBuy *V) error) error {
	if keySell == keyBuy {
		return ErrSameKey
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	valueSell, okSell := store.items[keySell]
	valueBuy, okBuy := store.items[keyBuy]
	if !okSell || !okBuy {
		return ErrNotFound
	}

	if err := mutate(&valueSell, &valueBuy); err != nil{
		return err
	}

	store.items[keySell] = valueSell
	store.items[keyBuy] = valueBuy

	return nil
}



// хранилище данных, которое хранит ключи в порядке их добавления
type IndexedStore[K comparable, V any] struct {
	//требует уточнения
	mutex sync.RWMutex
	order []K
	byKey map[K]int //позволяет за О(1) узнать порядок ключа в срезе
	data  map[K]V   //храниоище значений по ключу
}

// func (indexStore *IndexedStore[K, V]) Update(uuidOrder uuid.UUID, f func(order enum.Order) enum.Order) {
// 	panic("unimplemented")
// }

func (indexStore *IndexedStore[K, V]) Get(key K) (V, bool) {
	indexStore.mutex.RLock()
	defer indexStore.mutex.RUnlock()

	value, ok := indexStore.data[key]
	return value, ok
}

func NewIndexedStore[K comparable, V any](capacity int) *IndexedStore[K, V] {
	return &IndexedStore[K, V]{
		order: make([]K, 0, capacity),
		byKey: make(map[K]int, capacity),
		data:  make(map[K]V, capacity),
	}
}

// добавляет новое значение или обновляет существующее
func (storage *IndexedStore[K, V]) Put(key K, newValue V) {
	storage.mutex.Lock()
	defer storage.mutex.Unlock()

	if _, ok := storage.byKey[key]; ok {
		storage.data[key] = newValue
		// fmt.Printf("Значение изменено с".value . "на")
		return
	}
	storage.byKey[key] = len(storage.order)
	storage.order = append(storage.order, key)
	storage.data[key] = newValue
	// //если ключа нет, то сохраняем текущую длину слайса как индекс для нового ключа
	// storage.byKey[key] = len(storage.order)
	// //добавляем ключ в конец среза, чтобы сохранить порядок добавления
	// storage.order = append(storage.order, key)
	// //сохраняем значение в хранилище
	// storage.data[key] = newValue
}

func (storage *IndexedStore[K, V]) Delete(key K) bool {
	storage.mutex.Lock()
	defer storage.mutex.Unlock()

	indexInSlice, ok := storage.byKey[key]

	if !ok {
		return false
	}

	//находим индекс последнего элемента слайса
	lastIndex := len(storage.order) - 1
	//если индекс текущего ключа не равен индексу последнего элемента
	if indexInSlice != lastIndex {
		//то сохраняем значение последнего элемента
		lastValue := storage.order[lastIndex]
		//ставим его на место удаляемого элемента
		storage.order[indexInSlice] = lastValue
		//обновляем индекс последнего элемента в byKey
		storage.byKey[lastValue] = indexInSlice
	}

	//уменьшаем слайс на один элемент
	storage.order = storage.order[:lastIndex]

	//удаляем ключ из индексов и хранилища
	delete(storage.byKey, key)
	delete(storage.data, key)

	return true
}

// возвращает срез значений в порядке добавления ключей
func (indexStore *IndexedStore[K, V]) Ordered() []V {
	indexStore.mutex.RLock()
	defer indexStore.mutex.RUnlock()

	out := make([]V, len(indexStore.order))
	for index, key := range indexStore.order {
		out[index] = indexStore.data[key]
	}
	return out
}

type Storage[T comparable] struct {
	storage map[T]struct{}
} //хранение универсальных множеств

func NewStorage[T comparable](capacity int) *Storage[T] {
	return &Storage[T]{
		storage: make(map[T]struct{}, capacity),
	}
}

func (storage *Storage[T]) Add(value T) {
	storage.storage[value] = struct{}{}
}

func (storage *Storage[T]) Remove(value T) {
	delete(storage.storage, value)
}

func (storage *Storage[T]) Has(value T) bool {
	_, ok := storage.storage[value]
	return ok
}

func (storage *Storage[T]) Lenght() int {
	return len(storage.storage)
}

func (storage *Storage[T]) Items() []T {
	outSlice := make([]T, 0, len(storage.storage))
	for value := range storage.storage {
		outSlice = append(outSlice, value)
	}
	return outSlice
}
