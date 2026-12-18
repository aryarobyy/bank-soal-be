package docs

import "latih.in-be/internal/model"

var xlsPathDocs = []ep{
	{method: "GET", path: "/xlspath/", tag: "xlspath", summary: "Daftar file xls", roles: adminOnly, params: page, res: arr[model.XlsPathResponse]()},
	{method: "GET", path: "/xlspath/id", tag: "xlspath", summary: "Ambil file xls berdasarkan ID", roles: adminOnly, params: p(qi("id", true)), res: ok[model.XlsPathResponse]()},
	{method: "GET", path: "/xlspath/download", tag: "xlspath", summary: "Unduh file xls", roles: adminOnly, params: p(qi("id", true)), desc: "Mengembalikan file, bukan JSON."},
	{method: "DELETE", path: "/xlspath/", tag: "xlspath", summary: "Hapus file xls", roles: adminOnly, params: p(qi("id", true)), res: ok[any]()},
}
