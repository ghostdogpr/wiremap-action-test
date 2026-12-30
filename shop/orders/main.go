package main

func main() {
	openDatabase("orders-db")
	publish("order-created")
}
