package book

import (
	"sync"
)

type Side Uint8

const (
	Buy Side  = iota
	Sell
)

type OrderType Uint8

const (
	Limit OrderType = iota
	Market
	Cancle
)


type Order struct{
	Id uint64
	UserId uint64
	Price uint64
	Quantity uint64
	Side Side
	Type OrderType``
	Timestamp int64

	Prev *Order
	Next *Order
	Level *PriceLevel

}


func (o *Order) Reset(){
	o.Id = 0
	o.UserId = 0
	o.Price = 0
	o.Quantity = 0
	o.Side = 0
	o.Type = 0
	o.Timestamp = 0
	
	o.Prev = nil
	o.Next = nil
	o.Level = nil
}



var orderPool=sync.Pool{
	New: func() interface{}{
		return &Order{}
	},
}



func AcquireOrder() *Order{
	return orderPool.Get().(*Order)
}


func ReleaseOrder(o *Order){
	o.Reset()
	orderPool.Put(o)
}