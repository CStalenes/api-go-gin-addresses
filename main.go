package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type Response struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type     string   `json:"type"`
	Geometry Geometry `json:"geometry"`
}

type Geometry struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

// readCSVFile lit un fichier CSV et retourne toutes les lignes
func readCSVFile(filename string) ([][]string, error) {
	// Ouvrir le fichier CSV
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Créer un lecteur CSV
	reader := csv.NewReader(file)

	// Lire toutes les lignes du CSV
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	return records, nil
}

func main() {
	resp, err := http.Get("https://data.geopf.fr/geocodage/search?q=paris")
	if err != nil {
		log.Fatalln(err)
	}
	
	defer resp.Body.Close()

	// Lire le fichier CSV des antennes mobiles
	records, err := readCSVFile("2018_01_Sites_mobiles_2G_3G_4G_France_metropolitaine_L93_ver2(3).csv")
	if err != nil {
		fmt.Println("Erreur lors de la lecture du CSV:", err)
		return
	}

	// Afficher quelques lignes du CSV (sauter l'en-tête)
	fmt.Println("\n Antennes mobiles en France:")
	fmt.Println("Format CSV: Operateur, X, Y, 2G, 3G, 4G")
	fmt.Println("----------------------------------------")
	
	count := 0
	for i, ligne := range records {
		// Ignorer l'en-tête (première ligne)
		if i == 0 {
			continue
		}
		
		// Vérifier que la ligne a le bon nombre de colonnes
		if len(ligne) != 6 {
			continue
		}
		
		// Afficher seulement les 5 premières lignes
		if count < 5 {
			fmt.Printf("Opérateur: %-10s | Coord X: %-10s | Coord Y: %-10s | 2G:%s 3G:%s 4G:%s\n", 
				ligne[0], ligne[1], ligne[2], ligne[3], ligne[4], ligne[5])
			count++
		}
	}
	fmt.Printf("\nTotal d'antennes: %d\n\n", len(records)-1)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println(string(body))


	var result Response
	err = json.Unmarshal(body, &result)
	if err != nil {
		log.Fatal(err)
	}

	if len(result.Features) > 0 {
		lon := result.Features[0].Geometry.Coordinates[0]
		lat := result.Features[0].Geometry.Coordinates[1]

		fmt.Println("Latitude :", lat)
		fmt.Println("Longitude:", lon)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Bienvenue sur mon API Go !")
	})

	fmt.Println("Le port 8080 est utilisé pour lancer l'API Go !")
	http.ListenAndServe(":8080", nil)

}

