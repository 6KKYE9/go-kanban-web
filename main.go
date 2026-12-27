package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"go-kanban-web/internal/kanban"
)

var store *kanban.Store

func run() error {
	port := flag.Int("port", 8080, "监听端口")
	dbPath := flag.String("db", "kanban.json", "数据文件")
	flag.Parse()

	var err error
	store, err = kanban.Load(*dbPath, "默认看板")
	if err != nil {
		return err
	}

	http.HandleFunc("/", index)
	http.HandleFunc("/api/columns", columns)
	http.HandleFunc("/api/cards", cards)
	http.HandleFunc("/api/add", addCard)
	http.HandleFunc("/api/move", moveCard)
	http.HandleFunc("/api/delete", deleteCard)

	fmt.Printf("看板运行在 http://localhost:%d\n", *port)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", *port),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

func index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

func columns(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode([]string{"todo", "doing", "done"})
}

func cards(w http.ResponseWriter, r *http.Request) {
	col := r.URL.Query().Get("column")
	list := store.ByColumn(col)
	if list == nil {
		list = []kanban.Card{}
	}
	json.NewEncoder(w).Encode(list)
}

func addCard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only", 405)
		return
	}
	title := r.FormValue("title")
	desc := r.FormValue("desc")
	if title == "" {
		http.Error(w, "标题不能为空", 400)
		return
	}
	c := store.AddCard(title, desc, "todo")
	store.Save()
	json.NewEncoder(w).Encode(c)
}

func moveCard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only", 405)
		return
	}
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	col := r.FormValue("column")
	if !store.MoveCard(id, col) {
		http.Error(w, "没找到", 404)
		return
	}
	store.Save()
	fmt.Fprint(w, "ok")
}

func deleteCard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only", 405)
		return
	}
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if !store.DeleteCard(id) {
		http.Error(w, "没找到", 404)
		return
	}
	store.Save()
	fmt.Fprint(w, "ok")
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

const html = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>看板</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,sans-serif;background:#f5f5f5;color:#333}
h1{text-align:center;padding:20px;background:#fff;box-shadow:0 1px 3px rgba(0,0,0,.1)}
.board{display:flex;gap:16px;padding:16px;max-width:1200px;margin:0 auto;min-height:70vh}
.col{flex:1;background:#ebecf0;border-radius:8px;padding:12px}
.col h2{font-size:16px;margin-bottom:8px;color:#5e6c84}
.card{background:#fff;border-radius:6px;padding:12px;margin-bottom:8px;box-shadow:0 1px 2px rgba(0,0,0,.1);cursor:move}
.card .title{font-weight:600;margin-bottom:4px}
.card .meta{font-size:12px;color:#999;display:flex;justify-content:space-between}
.card .del{color:#e74c3c;cursor:pointer;font-size:12px}
.add-form{max-width:1200px;margin:0 auto;padding:0 16px 16px;display:flex;gap:8px}
.add-form input{padding:8px 12px;border:1px solid #ddd;border-radius:6px;font-size:14px;flex:1}
.add-form button{padding:8px 16px;background:#0079bf;color:#fff;border:none;border-radius:6px;cursor:pointer;font-size:14px}
</style>
</head>
<body>
<h1>看板</h1>
<div class="add-form">
<input id="newTitle" placeholder="新任务...">
<button onclick="add()">添加</button>
</div>
<div class="board">
<div class="col" id="col-todo" ondrop="drop(event,'todo')" ondragover="allowDrop(event)"><h2>待办</h2></div>
<div class="col" id="col-doing" ondrop="drop(event,'doing')" ondragover="allowDrop(event)"><h2>进行中</h2></div>
<div class="col" id="col-done" ondrop="drop(event,'done')" ondragover="allowDrop(event)"><h2>完成</h2></div>
</div>
<script>
function allowDrop(e){e.preventDefault()}
function drop(e,col){e.preventDefault();var id=e.dataTransfer.getData('text');fetch('/api/move',{method:'POST',body:new URLSearchParams({id:id,column:col})}).then(load)}
async function load(){
var resp=await fetch('/api/cards?column=');
var cards=await resp.json();
['todo','doing','done'].forEach(function(col){
var el=document.getElementById('col-'+col);
el.querySelectorAll('.card').forEach(function(c){c.remove()});
cards.filter(function(c){return c.column===col}).forEach(function(c){
var div=document.createElement('div');
div.className='card';
div.draggable=true;
div.id='card-'+c.id;
div.addEventListener('dragstart',function(e){e.dataTransfer.setData('text',c.id.toString())});
div.innerHTML='<div class="title">'+c.title+'</div><div class="meta"><span>'+c.created.substring(0,10)+'</span><span class="del" onclick="del('+c.id+')">删除</span></div>';
el.appendChild(div)
})
})
}
function add(){
var t=document.getElementById('newTitle').value;
if(!t)return;
fetch('/api/add',{method:'POST',body:new URLSearchParams({title:t})}).then(function(){document.getElementById('newTitle').value='';load()})
}
function del(id){if(confirm('确认删除？'))fetch('/api/delete',{method:'POST',body:new URLSearchParams({id:id})}).then(load)}
load()
</script>
</body>
</html>`
