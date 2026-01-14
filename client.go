package main

import (
	"context"
	mainapipb "grpc_Server_client/proto/gen"
	"io"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main(){
	 conn , err :=grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	 if err !=nil{
		log.Fatalln(err)
	 }
  defer conn.Close()

  client :=mainapipb.NewCalculatorClient(conn)
  

  ctx := context.Background()

  req := &mainapipb.FibonacciRequest{
	N: 10,
  }

  stream , err :=client.GenerateFibbonacci(ctx , req)
  	 if err !=nil{
		log.Fatalln(err)
	 }
	 for {

		 resp , err :=stream.Recv()
		 if err== io.EOF{
			log.Println("End of stream")
		 }
		  if err !=nil{
			log.Fatalln("Error receiving data",err)
		 }
		 log.Println("Fibonacci number :",resp.GetNumber())
	 }

}