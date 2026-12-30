package main

func main() {
	openDatabase("orders-db")
	publish("order-placed")
	charge("https://payments.example.com")
}
