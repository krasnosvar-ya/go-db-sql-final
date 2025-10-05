package main

import (
	"database/sql"
	"fmt"
	"log"
)

// Это структура, которая хранит объект *sql.DB.
// *sql.DB в Go — это подключение к базе (на самом деле пул соединений).
// То есть ParcelStore — это «обёртка» над базой, в которой будут методы для работы с таблицей посылок.
type ParcelStore struct {
	db *sql.DB
}

// NewParcelStore - это просто конструктор для создания ParcelStore.
// Она принимает готовое подключение (*sql.DB).
// Возвращает ParcelStore, где это подключение сохранено в поле db.
func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// Вместо того чтобы везде по коду напрямую дергать db.Exec, db.QueryRow и т. д.,
// ты описываешь методы у ParcelStore, например:
//
//	func (ps ParcelStore) AddParcel(id int, name string) error {
//		_, err := ps.db.Exec("INSERT INTO parcels (id, name) VALUES (?, ?)", id, name)
//	}
//
// И дальше используешь:
// err := store.AddParcel(1, "Box")
func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	// 	type Parcel struct {
	// 	Number    int
	// 	Client    int
	// 	Status    string
	// 	Address   string
	// 	CreatedAt string
	// }

	res, err := s.db.Exec(
		"INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	// return 0, nil
	return int(id), nil

}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка

	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := s.db.QueryRow(
		"SELECT number, client, status, address, created_at FROM parcel WHERE number = :number",
		sql.Named("number", number),
	).Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client

	DbRows := Parcel{}
	// здесь из таблицы может вернуться несколько строк,
	// применяем Query вметсо QueryRow
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client", sql.Named("client", client))
	if err != nil {
		log.Println(err)
	}
	defer rows.Close()
	// заполните срез Parcel данными из таблицы
	var res []Parcel
	for rows.Next() {
		err := rows.Scan(&DbRows.Number, &DbRows.Client, &DbRows.Status, &DbRows.Address, &DbRows.CreatedAt)
		if err != nil {
			log.Println(err)
		}
		structToFillAsParcel := Parcel{
			Number:    DbRows.Number,
			Client:    DbRows.Client,
			Status:    DbRows.Status,
			Address:   DbRows.Address,
			CreatedAt: DbRows.CreatedAt,
		}
		res = append(res, structToFillAsParcel)
		// http://go-database-sql.org/errors.html
		if err = rows.Err(); err != nil {
			log.Println(err)
		}
	}

	return res, err
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	// напишите здесь код для добавления новой записи в таблицу clients
	_, err := s.db.Exec(
		"UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number),
	)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	query := `UPDATE parcel SET address = :address WHERE number = :number AND status = 'registered'`
	_, err := s.db.Exec(
		query,
		sql.Named("address", address),
		sql.Named("number", number),
	)
	if err != nil {
		return fmt.Errorf("failed to update address: %w", err)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	query := `DELETE FROM parcel WHERE number = :number AND status = 'registered'`
	_, err := s.db.Exec(
		query,
		sql.Named("number", number),
	)
	if err != nil {
		return fmt.Errorf("failed to delete row: %w", err)
	}

	return nil
}
