package transit

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"octara-maps-proxy/internal/api/routes"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("sqlite3", "file:data/tiles/transit/tile.mbtiles?mode=ro")
	if err != nil {
		panic("Impossible d'ouvrir le fichier mbtiles: " + err.Error())
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	routes.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/tiles/transit/:z/:x/:y",
		Handler: handleTransitTile,
	})
}

func handleTransitTile(c *gin.Context) {
	z, errZ := strconv.Atoi(c.Param("z"))
	x, errX := strconv.Atoi(c.Param("x"))

	yStr := strings.TrimSuffix(c.Param("y"), ".pbf")
	y, errY := strconv.Atoi(yStr)

	if errZ != nil || errX != nil || errY != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid settings"})
		return
	}

	tmsY := (1 << z) - 1 - y

	var tileData []byte
	query := "SELECT tile_data FROM tiles WHERE zoom_level = ? AND tile_column = ? AND tile_row = ?"

	err := db.QueryRow(query, z, x, tmsY).Scan(&tileData)
	if err != nil {
		if err == sql.ErrNoRows {
			c.Status(http.StatusNoContent)
			return
		}

		log.Printf("[ERR] Erreur SQLite %d/%d/%d : %v", z, x, y, err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error while reading",
			"details": err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/x-protobuf")
	c.Header("Content-Encoding", "gzip")
	c.Header("Access-Control-Allow-Origin", "*")

	c.Data(http.StatusOK, "application/x-protobuf", tileData)
}
