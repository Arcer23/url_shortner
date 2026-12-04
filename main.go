package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
)

type URL struct{
	ID string `json:"id"`
	OriginalURl string `json:"original_url"`
	ShortURl string `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
	
}

var urlDB = make(map[string]URL)

func generatingShortURL(OriginalURl string) string{
	hasher := md5.New()
	hasher.Write([]byte(OriginalURl))
	// fmt.Println("hasher : ", hasher)
	data := hasher.Sum(nil)
	// fmt.Println("hasher data : ", data)
	hash := hex.EncodeToString(data)
	// fmt.Println("encoded string ", hash)
	// fmt.Println("final string", hash[:8])
	return hash[:8]
}
func creatingURL(originalURl string) string {
	short_url := generatingShortURL(originalURl)
	id := short_url
	urlDB[id] = URL{
		ID : id ,
		OriginalURl : originalURl,
		ShortURl : short_url,
		CreationDate : time.Now(),
	}
	return short_url
}


func main(){


	result := generatingShortURL("pranishkadel.com")
	fmt.Println("this is the result of the url_shortner -> ", result)

	port := 8000
	if port != 0{
		fmt.Println("the server is running on the port 8000")
	}
	

}