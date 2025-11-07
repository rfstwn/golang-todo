package main

import (
	"database/sql"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)


type Activity struct{
	ID int `json:"id"`
	Title string `json:"title" validate:"required"`
	Description string `json:"desc" validate:"required"`
	Category string	`json:"cat" validate:"required,oneof=TASK EVENT MEETING"`
	ActivityDate time.Time `json:"activity_date" validate:"required"`
	Status string `json:"status"`
	CreatedAdd time.Time `json:"created_add"`
}

type UpdateStatusRequest struct {
    Status string `json:"status"`
}

func initDB() (*sql.DB, error){
	dns := "user=postgres.albwbbstdemjlgmwcdvu password=@R1f1234 host=aws-1-ap-southeast-1.pooler.supabase.com port=6543 dbname=postgres"
	db, err := sql.Open("postgres", dns)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func main () {
	db, err := initDB()
	if err != nil{
		panic(err)
	}

	defer db.Close()
	app := fiber.New()
	validate := validator.New()

	app.Get("/activities", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT * FROM activities")

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		defer rows.Close()

		var activites []Activity
		for rows.Next(){
			var activity Activity
			err = rows.Scan(
				&activity.ID,
				&activity.Title,
				&activity.Description,
				&activity.Category,
				&activity.ActivityDate,
				&activity.Status,
				&activity.CreatedAdd,
			)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
			}
			activites = append(activites, activity)
		}
		return c.Status(fiber.StatusOK).JSON(activites)
	})

	app.Post("/activities", func(c *fiber.Ctx) error{
		var activity Activity
		err := c.BodyParser(&activity)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}

		if err = validate.Struct(&activity); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message":err.Error()})
		}
		
		sqlStatement := `INSERT INTO activities (title, description, category, activity_date, status) VALUES ($1, $2, $3, $4, $5) RETURNING id, status`
		err = db.QueryRow(sqlStatement, activity.Title, activity.Description, activity.Category, activity.ActivityDate, "NEW").Scan(&activity.ID, &activity.Status)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message":"success", "data":activity})
	})
	
	app.Put("/activities/:id", func(c *fiber.Ctx) error{
		id  := c.Params("id")
		//Check is id available
		err = db.QueryRow("SELECT id FROM activities WHERE id = $1", id).Scan(&id)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message":"activity not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}

		var activity Activity
		err := c.BodyParser(&activity)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}

		if err = validate.Struct(&activity); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message":err.Error()})
		}
		
		sqlStatement := `UPDATE activities SET title=$2, description=$3, category=$4, activity_date=$5 WHERE id=$1 RETURNING id, status`
		err = db.QueryRow(sqlStatement, id, activity.Title, activity.Description, activity.Category, activity.ActivityDate).Scan(&activity.ID, &activity.Status)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message":"success", "data":activity})
	})

	app.Delete("/activities/:id", func(c *fiber.Ctx) error{
		id  := c.Params("id")
		//Check is id available
		err = db.QueryRow("SELECT id FROM activities WHERE id = $1", id).Scan(&id)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message":"activity not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		sqlStatement := `DELETE FROM activities WHERE id = $1`
		_, err = db.Exec(sqlStatement, id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message":"success"})
	})

	app.Patch("/activities/:id", func(c *fiber.Ctx) error{
		id  := c.Params("id")
		//Check is id available
		err = db.QueryRow("SELECT id FROM activities WHERE id = $1", id).Scan(&id)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message":"activity not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}

		var status UpdateStatusRequest
		err := c.BodyParser(&status)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		
		sqlStatement := `UPDATE activities SET status=$2 WHERE id=$1`
		_, err = db.Exec(sqlStatement, id, status.Status)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message":err.Error()})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message":"success"})
	})
	app.Listen(":8081")
}