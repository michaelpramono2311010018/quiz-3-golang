Quiz 3 - REST API Buku Golang

API ini dibuat dengan menggunakan Golang, framework Gin, dan database PostgreSQL. Menyediakan fungsi CRUD (Create, Read, Update, Delete) untuk pengelolaan data buku.

//Fitur Utama

1. Middleware Basic Auth: Semua endpoint buku dilindungi oleh Basic Auth (Username: admin, Password: password).

2. Auto Table Generation: Tabel database dibuat otomatis saat aplikasi pertama kali dijalankan.

3. Validasi Tahun: release_year wajib diisi antara tahun 1980 hingga 2024.

4. Auto-Konversi Ketebalan: Kolom thickness tidak diinput manual. Otomatis menjadi "tebal" jika total_page > 100, dan "tipis" jika <= 100.

5. Error Handling: Memberikan respon error jika mencoba update atau delete buku yang ID-nya tidak ada.

//Base URL

Jika dijalankan lokal: http://localhost:8080
Jika di Railway: [Masukkan URL Railway kamu disini]

Endpoint Tersedia

Method

Endpoint

Deskripsi

GET

/api/books

Mengambil semua data buku

GET

/api/books/:id

Mengambil detail buku berdasarkan ID

POST

/api/books

Menambahkan data buku baru

PUT

/api/books/:id

Mengupdate data buku

DELETE

/api/books/:id

Menghapus buku berdasarkan ID

Contoh Request Body (POST / PUT)

{
    "title": "Bumi Manusia",
    "description": "Karya Pramoedya",
    "image_url": "[http://example.com/bumi.jpg](http://example.com/bumi.jpg)",
    "release_year": 1980,
    "price": 95000,
    "total_page": 500,
    "category_id": 1
}


Catatan: Parameter thickness akan diproses secara otomatis oleh sistem backend (tidak perlu dikirim dalam JSON).