package store

import "github.com/kakjzi/lanchat/internal/protocol"

type Room struct {
	ID   string
	Name string
}

func (db *DB) EnsureGeneralRoom() error {
	_, err := db.conn.Exec(
		"INSERT OR IGNORE INTO rooms (id, name, joined) VALUES (?, ?, 1)",
		protocol.GeneralRoomID, protocol.GeneralRoomName,
	)
	return err
}

func (db *DB) SaveRoom(id, name string) error {
	_, err := db.conn.Exec(
		"INSERT OR IGNORE INTO rooms (id, name, joined) VALUES (?, ?, 1)",
		id, name,
	)
	return err
}

func (db *DB) GetJoinedRooms() ([]Room, error) {
	rows, err := db.conn.Query("SELECT id, name FROM rooms WHERE joined = 1 ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []Room
	for rows.Next() {
		var r Room
		if err := rows.Scan(&r.ID, &r.Name); err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
	}
	return rooms, nil
}

func (db *DB) LeaveRoom(id string) error {
	_, err := db.conn.Exec("UPDATE rooms SET joined = 0 WHERE id = ?", id)
	return err
}

func (db *DB) GetRoomIDs() ([]string, error) {
	rows, err := db.conn.Query("SELECT id FROM rooms WHERE joined = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
