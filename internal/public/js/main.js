const API_BASE = "/api";
let token = localStorage.getItem("token") || "";

function toggleTheme() {
  document.body.classList.toggle("light-mode");
  document.body.classList.toggle("dark-mode");

  if (document.body.classList.contains("dark-mode")) {
    localStorage.setItem("theme", "dark");
  } else {
    localStorage.setItem("theme", "light");
  }
}

const savedTheme = localStorage.getItem("theme");
if (
  savedTheme === "dark" ||
  (!savedTheme && window.matchMedia("(prefers-color-scheme: dark)").matches)
) {
  document.body.classList.add("dark-mode");
  document.body.classList.remove("light-mode");
} else {
  document.body.classList.add("light-mode");
  document.body.classList.remove("dark-mode");
}

function setToken(t) {
  token = t;
  localStorage.setItem("token", t);
  document.getElementById("token-display").innerText = token
    ? "Đã đăng nhập (token: " + token.substring(0, 20) + "...)"
    : "";
}

if (token) setToken(token);

async function request(method, url, body = null) {
  const headers = {
    "Content-Type": "application/json",
  };
  if (token) headers["Authorization"] = `Bearer ${token}`;

  const res = await fetch(API_BASE + url, {
    method,
    headers,
    body: body ? JSON.stringify(body) : null,
  });

  if (res.status === 401) {
    alert("Phiên đăng nhập hết hạn. Vui lòng đăng nhập lại.");
    localStorage.removeItem("token");
    setToken("");
    return null;
  }

  return res;
}

async function login() {
  const username = document.getElementById("username").value;
  const password = document.getElementById("password").value;

  const res = await fetch("/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });

  if (res.ok) {
    const data = await res.json();
    setToken(data.access_token);
    alert("Đăng nhập thành công!");
    loadAlbums();
  } else {
    alert("Sai tên đăng nhập hoặc mật khẩu");
  }
}

async function loadAlbums() {
  const res = await request("GET", "/albums");
  if (!res) return;

  const albums = await res.json();
  const tbody = document.querySelector("#albums-table tbody");
  tbody.innerHTML = "";

  albums.forEach((a) => {
    const tr = document.createElement("tr");
    tr.innerHTML = `
      <td>${a.id}</td>
      <td>${a.title}</td>
      <td>${a.artist}</td>
      <td>${a.price.toLocaleString()} ₫</td>
      <td>${a.owner_id}</td>
      <td>
        <button class="btn btn-sm btn-warning" onclick="editAlbum('${a.id}')">Sửa</button>
        <button class="btn btn-sm btn-danger" onclick="deleteAlbum('${a.id}')">Xóa</button>
      </td>
    `;
    tbody.appendChild(tr);
  });
}

function showCreateForm() {
  document.getElementById("modalTitle").textContent = "Thêm Album Mới";
  document.getElementById("edit-id").value = "";
  document.getElementById("title").value = "";
  document.getElementById("artist").value = "";
  document.getElementById("price").value = "";
  new bootstrap.Modal(document.getElementById("albumModal")).show();
}

async function editAlbum(id) {
  const res = await request("GET", `/albums/${id}`);
  if (!res) return;

  const a = await res.json();
  document.getElementById("modalTitle").textContent = "Sửa Album";
  document.getElementById("edit-id").value = a.id;
  document.getElementById("title").value = a.title;
  document.getElementById("artist").value = a.artist;
  document.getElementById("price").value = a.price;
  new bootstrap.Modal(document.getElementById("albumModal")).show();
}

async function saveAlbum() {
  const id = document.getElementById("edit-id").value;
  const data = {
    title: document.getElementById("title").value,
    artist: document.getElementById("artist").value,
    price: parseFloat(document.getElementById("price").value),
  };

  let res;
  if (id) {
    res = await request("PUT", `/albums/${id}`, data); // hoặc PATCH nếu muốn
  } else {
    res = await request("POST", "/albums", data);
  }

  if (res && res.ok) {
    bootstrap.Modal.getInstance(document.getElementById("albumModal")).hide();
    loadAlbums();
  } else {
    alert("Lỗi khi lưu album");
  }
}

async function deleteAlbum(id) {
  if (!confirm("Xác nhận xóa?")) return;

  const res = await request("DELETE", `/albums/${id}`);
  if (res && res.ok) {
    loadAlbums();
  } else {
    alert("Không thể xóa (có thể không phải owner)");
  }
}

if (token) loadAlbums();
