 //this bok package is a single threaded limit order book and matching engine

 package book

 type Side uint8

 const (
	 Buy Side= iota
	 Sell
 )
 // Order is one order adn also a node to its price level
 type Order struct{
	 Id, UserId uint64
	 Side Side
	 Price int64 
	 Qty int64



	 prev,next *Order
	 level *Pricelevel
 }
// this the trade structure how data related to it will be accepted
 type Trade struct{
	 MarketId, TakerId uint64
	 Price int64
	 Qty in64
 }
