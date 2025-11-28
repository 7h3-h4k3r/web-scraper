package main

import (
	"fmt"
	"net/http"
	"time"
	"golang.org/x/net/html"
)
func getTitle(url string,title chan <- string){

	defer func(){
		if err := recover(); err !=nil{
			title<-fmt.Sprintf("[Err] un-known error found some think is wrong %v",err)
		}
	}()

	client := http.Client{
		Timeout :5 * time.Second,
	}

	resp , err := client.Get(url)
	if err != nil {
		title <- fmt.Sprintf("[Err] : Failed to Flecth The %s Host [%v]",url,err)
		return 
	}
	defer resp.Body.Close()
	tokenizer := html.NewTokenizer(resp.Body)
	for {

		tokenType := tokenizer.Next()
		if tokenType == html.ErrorToken{
			title <- fmt.Sprintf("[Err] : Title not found the url %s",url)
			return 
		}

		token := tokenizer.Token()
		if tokenType == html.StartTagToken && token.Data == "title"{
			tokenizer.Next()
			tit := tokenizer.Token().Data 
			title <- fmt.Sprintf("Title for %s [+_-] Success , %s",url,tit)
			return 
		}
	
	}	


	
}
func main(){
	urls := []string{
		"https://selfmade.ninja",
		"https://github.com",
		"https://google.com",
		"https://un-knowurl.com",
	}

	title := make(chan string)

	for _ , url := range urls{
		go getTitle(url,title)
	}
	
	for i:=0;i <len(urls);i++{
		fmt.Println(<-title)
	}
}