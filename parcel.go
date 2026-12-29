package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec(`INSERT INTO parcel (client, status, address, created_at)
	VALUES (?, ?, ?, ?)`, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("add parcel: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	p := Parcel{}

	err := s.db.QueryRow(`SELECT number, client, status,
	address, created_at FROM parcel WHERE number = ?`, number).Scan(
		&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt,
	)
	if err != nil {
		return Parcel{}, fmt.Errorf("get parcel %d: %w", number, err)
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(`SELECT number, client, status, address,
	created_at FROM parcel WHERE client = ?`, client)
	if err != nil {
		return nil, fmt.Errorf("get by client %d, %w", client, err)
	}
	defer rows.Close()
	var res []Parcel
	for rows.Next() {
		p := Parcel{}
		err := rows.Scan(
			&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan parcel: %w", err)
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	res, err := s.db.Exec(`UPDATE parcel SET status = ? WHERE number = ?`, status, number)
	if err != nil {
		return fmt.Errorf("set status: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("parcel %d not found", number)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	res, err := s.db.Exec(`UPDATE parcel SET address = ? WHERE number = ? AND status = ?`,
		address, number, ParcelStatusRegistered)
	if err != nil {
		return fmt.Errorf("set address: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if n == 0 {
		return fmt.Errorf("cannot update address for parcel %d", number)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	res, err := s.db.Exec(`DELETE FROM parcel WHERE number = ? AND status = ?`,
		number, ParcelStatusRegistered)
	if err != nil {
		return fmt.Errorf("delete parcel: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete parcel: %w", err)
	}

	if n == 0 {
		return fmt.Errorf("cannot delete parcel %d", number)
	}

	return nil
}
