package docs

import "latih.in-be/internal/model"

type userForm struct {
	Name         string `json:"name,omitempty"`
	Email        string `json:"email,omitempty"`
	Username     string `json:"username,omitempty"`
	Nim          string `json:"nim,omitempty"`
	Nip          string `json:"nip,omitempty"`
	Major        string `json:"major,omitempty"`
	Faculty      string `json:"faculty,omitempty"`
	AcademicYear string `json:"academic_year,omitempty"`
	Role         string `json:"role,omitempty" enum:"admin,user,super_admin,lecturer"`
	Status       string `json:"status,omitempty" enum:"passed,not_passed"`
	ImgDelete    bool   `json:"img_delete,omitempty"`
	Image        string `json:"image,omitempty" format:"binary" doc:"Foto profil"`
}

var userDocs = []ep{
	{method: "POST", path: "/user/login", tag: "user", summary: "Login", public: true, json: model.LoginCredential{}, res: ok[any](), desc: "Access token ada di field `token`; refresh token dikirim lewat cookie."},
	{method: "GET", path: "/user/id", tag: "user", summary: "Ambil user berdasarkan ID", public: true, params: p(qi("id", true)), res: ok[model.UserResponse]()},
	{method: "GET", path: "/user/profile", tag: "user", summary: "Profil user yang sedang login", res: ok[model.UserResponse]()},
	{method: "POST", path: "/user/register", tag: "user", summary: "Daftarkan user", roles: adminSuper, json: model.RegisterCredential{}, res: ok[model.RegisterCredential]()},
	{method: "GET", path: "/user/email", tag: "user", summary: "Ambil user berdasarkan email", params: p(qs("email", true)), res: ok[model.UserResponse]()},
	{method: "GET", path: "/user/nim", tag: "user", summary: "Ambil user berdasarkan NIM", params: p(qs("nim", true)), res: ok[model.UserResponse]()},
	{method: "GET", path: "/user/nip", tag: "user", summary: "Ambil user berdasarkan NIP", params: p(qs("nip", true)), res: ok[model.UserResponse]()},
	{method: "GET", path: "/user/username", tag: "user", summary: "Ambil user berdasarkan username", params: p(qs("username", true)), res: ok[model.UserResponse]()},
	{method: "GET", path: "/user/name", tag: "user", summary: "Cari user berdasarkan nama", params: withPage(qs("name", false)), res: lst[model.UserResponse]()},
	{method: "GET", path: "/user/role", tag: "user", summary: "Daftar user berdasarkan role", params: withPage(qs("role", true)), res: lst[model.UserResponse]()},
	{method: "GET", path: "/user/", tag: "user", summary: "Daftar user", params: page, res: lst[model.UserResponse]()},
	{method: "PUT", path: "/user/{id}", tag: "user", summary: "Update user", params: p(pid()), form: userForm{}, res: ok[model.UserResponse]()},
	{method: "PUT", path: "/user/password", tag: "user", summary: "Ganti password user", roles: adminSuper, params: p(qi("id", true)), json: model.ChangePasswordCredential{}, res: ok[any]()},
	{method: "DELETE", path: "/user/{id}", tag: "user", summary: "Hapus user", params: p(pid()), res: ok[any]()},
	{method: "PUT", path: "/user/role", tag: "user", summary: "Ubah role user", roles: adminSuper, params: p(qi("id", true)), json: model.ChangeRoleCredential{}, res: ok[model.UserResponse]()},
	{method: "POST", path: "/user/generate", tag: "user", summary: "Buat user massal (NIM berurutan)", roles: adminOnly, params: p(qs("prefix", false), qi("start", true), qi("end", true)), json: model.BulkUserCredential{}, res: ok[any](), desc: "Hasil (NIM dan password) disimpan sebagai file xls, lihat /xlspath."},
	{method: "POST", path: "/user/logout", tag: "user", summary: "Logout", res: ok[any]()},
	{method: "POST", path: "/user/json", tag: "user", summary: "Impor user dari file JSON", roles: adminOnly, form: fileForm{}, res: ok[any]()},
}
