package main

import "fmt"

type Product struct{
	Name string
	Price float64
	Stock int
}

func(pro Product)TotalValue() float64{
	return pro.Price*float64(pro.Stock)
}

func(pro Product)IsInStock() bool{
	return pro.Stock>0
}

func(pro Product)PrintInfo(){
	fmt.Printf("商品：%s，单价：￥%.1f，库存：%d件\n",pro.Name,pro.Price,pro.Stock)
}

func(pro *Product)Restock(amount int){
	pro.Stock+=amount;
}

func(pro *Product)Sell(amount int)(success bool){
	if pro.Stock<amount{
		return false
	}else{
		pro.Stock-=amount
		return true
	}
}

func main(){
	var Gobook Product=Product{
		Name:"Go编程书",
		Price:89.5,
		Stock:10,
	}

	success:=Gobook.Sell(5)
	fmt.Printf("售卖5本：")
	if success==false{
		fmt.Printf("失败，库存不足\n")
	}else{
		fmt.Printf("成功，剩余库存：%d\n",Gobook.Stock)
	}

	Gobook.Restock(20)
	fmt.Printf("进货20本，当前库存：%d\n",Gobook.Stock)

	success=Gobook.Sell(30)
	fmt.Printf("售卖30本：")
	if success==false{
		fmt.Printf("失败，库存不足\n")
	}else{
		fmt.Printf("成功，剩余库存：%d\n",Gobook.Stock)
	}

	fmt.Printf("\n")
	fmt.Printf("商品信息：\n")
	Gobook.PrintInfo()
	fmt.Printf("库存总价值：%.2f\n",Gobook.TotalValue())
}