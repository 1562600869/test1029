package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) HandleOptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) RegisterMember(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Nickname string `json:"nickname"`
		Phone    string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "无效的请求参数"})
		return
	}

	if req.Nickname == "" || req.Phone == "" {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "昵称和手机号不能为空"})
		return
	}

	id, err := CreateMember(h.db, req.Nickname, req.Phone)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: "注册失败：" + err.Error()})
		return
	}

	member, err := GetMemberByPhone(h.db, req.Phone)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: "获取用户信息失败"})
		return
	}

	sendJSON(w, http.StatusOK, Response{Success: true, Data: map[string]interface{}{
		"id":       id,
		"nickname": member.Nickname,
		"phone":    member.Phone,
	}})
}

func (h *Handler) LoginMember(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "无效的请求参数"})
		return
	}

	member, err := GetMemberByPhone(h.db, req.Phone)
	if err != nil {
		sendJSON(w, http.StatusNotFound, Response{Success: false, Error: "用户不存在，请先注册"})
		return
	}

	sendJSON(w, http.StatusOK, Response{Success: true, Data: member})
}

func (h *Handler) GetMembers(w http.ResponseWriter, r *http.Request) {
	members, err := GetAllMembers(h.db)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, Response{Success: true, Data: members})
}

func (h *Handler) PublishBook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MemberID   int64  `json:"member_id"`
		Title      string `json:"title"`
		Author     string `json:"author"`
		ISBN       string `json:"isbn"`
		Condition  string `json:"condition"`
		BorrowOnly bool   `json:"borrow_only"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "无效的请求参数"})
		return
	}

	if req.MemberID == 0 || req.Title == "" || req.Author == "" || req.Condition == "" {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "必填项不能为空"})
		return
	}

	id, err := CreateBook(h.db, req.MemberID, req.Title, req.Author, req.ISBN, req.Condition, req.BorrowOnly)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: "发布失败：" + err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Success: true, Data: map[string]interface{}{"id": id}})
}

func (h *Handler) GetBooks(w http.ResponseWriter, r *http.Request) {
	memberIDStr := r.URL.Query().Get("member_id")
	availableOnly := r.URL.Query().Get("available_only") == "true"

	var books []Book
	var err error

	if memberIDStr != "" {
		memberID, _ := strconv.ParseInt(memberIDStr, 10, 64)
		if availableOnly {
			books, err = GetAvailableBooksByMember(h.db, memberID)
		} else {
			books, err = GetBooksByMember(h.db, memberID)
		}
	} else {
		books, err = GetAllBooks(h.db)
	}

	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, Response{Success: true, Data: books})
}

func (h *Handler) CreateExchangeRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RequesterID   int64 `json:"requester_id"`
		BookID        int64 `json:"book_id"`
		OfferedBookID int64 `json:"offered_book_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "无效的请求参数"})
		return
	}

	if req.RequesterID == 0 || req.BookID == 0 {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "申请者和书目不能为空"})
		return
	}

	id, err := CreateExchange(h.db, req.RequesterID, req.BookID, req.OfferedBookID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: "申请失败：" + err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Success: true, Data: map[string]interface{}{"id": id}})
}

func (h *Handler) GetExchanges(w http.ResponseWriter, r *http.Request) {
	ownerIDStr := r.URL.Query().Get("owner_id")
	requesterIDStr := r.URL.Query().Get("requester_id")

	var exchanges []Exchange
	var err error

	if ownerIDStr != "" {
		ownerID, _ := strconv.ParseInt(ownerIDStr, 10, 64)
		exchanges, err = GetExchangesByOwner(h.db, ownerID)
	} else if requesterIDStr != "" {
		requesterID, _ := strconv.ParseInt(requesterIDStr, 10, 64)
		exchanges, err = GetExchangesByRequester(h.db, requesterID)
	} else {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "必须指定 owner_id 或 requester_id"})
		return
	}

	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, Response{Success: true, Data: exchanges})
}

func (h *Handler) ConfirmExchange(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ExchangeID int64 `json:"exchange_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "无效的请求参数"})
		return
	}

	if err := ConfirmExchange(h.db, req.ExchangeID); err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: "确认失败：" + err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Success: true})
}

func (h *Handler) RejectExchange(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ExchangeID int64 `json:"exchange_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Error: "无效的请求参数"})
		return
	}

	if err := RejectExchange(h.db, req.ExchangeID); err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: "拒绝失败：" + err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Success: true})
}

func (h *Handler) GetMemberStats(w http.ResponseWriter, r *http.Request) {
	memberIDStr := r.URL.Query().Get("member_id")

	if memberIDStr != "" {
		memberID, _ := strconv.ParseInt(memberIDStr, 10, 64)
		stats, err := GetMemberStats(h.db, memberID)
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
			return
		}
		sendJSON(w, http.StatusOK, Response{Success: true, Data: stats})
	} else {
		stats, err := GetAllMemberStats(h.db)
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, Response{Success: false, Error: err.Error()})
			return
		}
		sendJSON(w, http.StatusOK, Response{Success: true, Data: stats})
	}
}

func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func (h *Handler) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.ServeIndex)
	mux.HandleFunc("/api/register", h.RegisterMember)
	mux.HandleFunc("/api/login", h.LoginMember)
	mux.HandleFunc("/api/members", h.GetMembers)
	mux.HandleFunc("/api/books", h.GetBooks)
	mux.HandleFunc("/api/books/publish", h.PublishBook)
	mux.HandleFunc("/api/exchanges", h.GetExchanges)
	mux.HandleFunc("/api/exchanges/request", h.CreateExchangeRequest)
	mux.HandleFunc("/api/exchanges/confirm", h.ConfirmExchange)
	mux.HandleFunc("/api/exchanges/reject", h.RejectExchange)
	mux.HandleFunc("/api/stats", h.GetMemberStats)
}
