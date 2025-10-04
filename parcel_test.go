package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	// db, err := // настройте подключение к БД
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	parcel.Number = id
	fmt.Printf("Новая посылка № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s\n",
		parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt)
	assert.NotEmpty(t, parcel)
	require.NoError(t, err)
	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	parcelGet, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, parcelGet.Number, parcel.Number)
	assert.Equal(t, parcelGet.Address, parcel.Address)
	assert.Equal(t, parcelGet.Client, parcel.Client)
	assert.Equal(t, parcelGet.Status, parcel.Status)
	assert.Equal(t, parcelGet.CreatedAt, parcel.CreatedAt)

	fmt.Printf("ParcelGet № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s\n",
		parcelGet.Number, parcelGet.Address, parcelGet.Client, parcelGet.CreatedAt)
	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	err = store.Delete(id)
	require.NoError(t, err)
	// проверьте, что посылку больше нельзя получить из БД
	parcelGet, err = store.Get(id)
	assert.Error(t, err)       // должна быть ошибка (например, "not found")
	assert.Empty(t, parcelGet) // или assert.Empty(t, parcel), если возвращается пустая структура
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	// db, err := // настройте подключение к БД
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	service := NewParcelService(store)
	id, err := store.Add(parcel)
	require.NoError(t, err)
	parcel.Number = id
	fmt.Printf("TestSetAddress. Новая посылка № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s\n",
		parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt)
	assert.NotEmpty(t, parcel)
	require.NoError(t, err)

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки:
	// регистрация посылки
	p, err := service.Register(parcel.Client, parcel.Address)
	require.NoError(t, err)

	// изменение адреса
	newAddress := "new test address"
	err = service.ChangeAddress(p.Number, newAddress)
	require.NoError(t, err)

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	parcelGet, err := store.Get(p.Number)
	require.NoError(t, err)
	assert.Equal(t, parcelGet.Address, newAddress)
	fmt.Printf("ParcelGet. № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s\n",
		parcelGet.Number, parcelGet.Address, parcelGet.Client, parcelGet.CreatedAt)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
    // prepare
    db, err := sql.Open("sqlite", "tracker.db")
    if err != nil {
        panic(err)
    }
    defer db.Close()
    store := NewParcelStore(db)
    service := NewParcelService(store)

    // add
    // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
    parcel := getTestParcel()
    id, err := store.Add(parcel)
    require.NoError(t, err)
    parcel.Number = id

    // set status
    // обновите статус, убедитесь в отсутствии ошибки
    // переводим статус с registered -> sent
    err = service.NextStatus(id)
    require.NoError(t, err)

    // check
    // получите добавленную посылку и убедитесь, что статус обновился
    got, err := store.Get(id)
    require.NoError(t, err)
    assert.Equal(t, ParcelStatusSent, got.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуре map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	// убедитесь в отсутствии ошибки
	require.NoError(t, err)
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	assert.Equal(t, len(parcels), len(storedParcels))

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		expected, ok := parcelMap[parcel.Number]
		require.True(t, ok)
		assert.Equal(t, expected.Number, parcel.Number)
		assert.Equal(t, expected.Client, parcel.Client)
		assert.Equal(t, expected.Status, parcel.Status)
		assert.Equal(t, expected.Address, parcel.Address)
		assert.Equal(t, expected.CreatedAt, parcel.CreatedAt)
	}
}
