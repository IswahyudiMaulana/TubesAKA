const $ = (id) => document.getElementById(id);
const state = { page: 1, limit: 20, pages: 1, total: 0, chart: null, debounce: null };
const api = async (path, options = {}) => {
  const response = await fetch(path, { headers: { "Content-Type": "application/json", ...(options.headers || {}) }, ...options });
  let data;
  try { data = await response.json(); } catch { throw new Error("Server Go tidak mengirim respons JSON yang valid."); }
  if (!response.ok || data.ok === false) throw new Error(data.message || `Permintaan gagal (${response.status}).`);
  return data;
};
const esc = (value) => String(value ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
const fmt = (value) => new Intl.NumberFormat("id-ID").format(value);
const showAlert = (id, message, error = false) => { const el = $(id); el.textContent = message; el.classList.remove("hidden", "alert-error"); if (error) el.classList.add("alert-error"); };
const clearAlert = (id) => $(id).classList.add("hidden");

function navigateTo(name) {
  const target = $(`section-${name}`);
  if (target) target.scrollIntoView({ behavior: "smooth", block: "start" });
  document.querySelectorAll(".nav-btn").forEach((b) => b.classList.toggle("active", b.dataset.section === name));
}
document.querySelectorAll(".nav-btn").forEach((button) => button.addEventListener("click", () => navigateTo(button.dataset.section)));

async function loadDataset() {
  try {
    const d = await api("/api/dataset");
    $("dash-total-packages").textContent = fmt(d.totalPackages);
    $("dash-dataset-meta").textContent = `${fmt(d.validCount)} baris valid · ${fmt(d.invalidCount)} diabaikan`;
    $("pkg-source-path").textContent = d.datasetSource || "amazon_delivery.csv";
    $("pkg-valid-info").textContent = fmt(d.validCount);
    $("pkg-invalid-info").textContent = fmt(d.invalidCount);
    const status = $("backend-status"); status.querySelector(".status-dot").classList.add("online"); $("backend-status-text").textContent = "Backend Go terhubung";
    const category = $("pkg-category-filter");
    const selected = category.value;
    category.innerHTML = '<option value="ALL">Semua Kategori</option>' + d.categories.map((c) => `<option value="${esc(c)}">${esc(c)}</option>`).join("");
    category.value = d.categories.includes(selected) ? selected : "ALL";
    if (d.hasOptimized) {
      $("dash-capacity").textContent = `${d.activeCapacity} kg`;
      $("dash-vehicle-meta").textContent = `Kendaraan: ${d.activeVehicle}`;
      $("dash-selected-weight").textContent = `${d.lastTotalWeight} kg`;
      $("dash-selected-count").textContent = `${d.lastSelectedCount} paket berhasil dimuat`;
      $("dash-max-value").textContent = fmt(d.lastMaxValue);
    }
    $("opt-n").max = Math.max(1, d.totalPackages); $("opt-n").value = Math.min(Number($("opt-n").value) || 20, d.totalPackages);
    $("cmp-n").max = Math.min(32, d.totalPackages); $("cmp-n").value = Math.min(Number($("cmp-n").value) || 20, 32, d.totalPackages);
    await loadPackages();
  } catch (error) {
    const status = $("backend-status"); status.querySelector(".status-dot").classList.add("offline"); $("backend-status-text").textContent = "Backend Go belum berjalan";
    $("pkg-table-body").innerHTML = `<tr><td colspan="7" class="empty-cell">${esc(error.message)} Jalankan <code>go run main.go data.go</code>, lalu buka <code>http://localhost:8080</code>.</td></tr>`;
    $("dash-dataset-meta").textContent = "Jalankan server Go untuk memuat CSV lokal";
  }
}

async function loadPackages() {
  const query = new URLSearchParams({ page: state.page, limit: state.limit, search: $("pkg-search").value, category: $("pkg-category-filter").value, status: $("pkg-status-filter").value });
  try {
    const d = await api(`/api/packages?${query}`); state.pages = d.totalPages; state.total = d.filteredCount;
    $("pkg-count-info").textContent = `Menampilkan ${fmt(d.filteredCount)} dari ${fmt(d.totalPackages)} paket`;
    $("pkg-page-info").textContent = `Halaman ${d.page} dari ${d.totalPages}`;
    $("pkg-prev-btn").disabled = d.page <= 1; $("pkg-next-btn").disabled = d.page >= d.totalPages;
    $("pkg-table-body").innerHTML = d.items.length ? d.items.map((p) => `<tr><td>${esc(p.id)}</td><td>${esc(p.name)}</td><td>${esc(p.category)}</td><td>${fmt(p.weight)}</td><td>${fmt(p.value)}</td><td><span class="status-badge ${p.status === "Terpilih" ? "selected" : p.status === "Tidak Terpilih" ? "unselected" : ""}">${esc(p.status)}</span></td><td><div class="row-actions"><button class="btn btn-sm btn-outline" onclick="editPackage('${esc(p.id)}')">Edit</button><button class="btn btn-sm btn-outline" onclick="deletePackage('${esc(p.id)}')">Hapus</button></div></td></tr>`).join("") : '<tr><td colspan="7" class="empty-cell">Tidak ada paket yang cocok dengan filter.</td></tr>';
  } catch (error) { showAlert("opt-alert", error.message, true); }
}
function changePackagePage(delta) { state.page = Math.max(1, Math.min(state.pages, state.page + delta)); loadPackages(); }
$("pkg-search").addEventListener("input", () => { clearTimeout(state.debounce); state.debounce = setTimeout(() => { state.page = 1; loadPackages(); }, 250); });
$("pkg-category-filter").addEventListener("change", () => { state.page = 1; loadPackages(); });
$("pkg-status-filter").addEventListener("change", () => { state.page = 1; loadPackages(); });
async function reloadDatasetFromCSV() { try { await api("/api/dataset?reload=1"); state.page = 1; await loadDataset(); } catch (e) { alert(e.message); } }
function openPackageModal() { $("pkg-form").reset(); $("form-mode").value = "add"; $("form-orig-id").value = ""; $("form-id").disabled = false; $("pkg-modal-title").textContent = "Tambah Paket Baru"; clearAlert("pkg-form-error"); $("pkg-modal").classList.remove("hidden"); }
function closePackageModal() { $("pkg-modal").classList.add("hidden"); }
async function editPackage(id) {
  try {
    const q = new URLSearchParams({ search: id, page: 1, limit: 100 }); const d = await api(`/api/packages?${q}`); const p = d.items.find((x) => x.id === id); if (!p) throw new Error("Paket tidak ditemukan.");
    $("form-mode").value = "edit"; $("form-orig-id").value = p.id; $("form-id").value = p.id; $("form-id").disabled = true; $("form-name").value = p.name; $("form-category").value = p.category; $("form-weight").value = p.weight; $("form-value").value = p.value; $("form-status").value = p.status; $("pkg-modal-title").textContent = "Edit Paket"; clearAlert("pkg-form-error"); $("pkg-modal").classList.remove("hidden");
  } catch (e) { alert(e.message); }
}
async function savePackage(event) {
  event.preventDefault(); clearAlert("pkg-form-error");
  const mode = $("form-mode").value; const payload = { id: mode === "edit" ? $("form-orig-id").value : $("form-id").value, name: $("form-name").value.trim(), category: $("form-category").value.trim(), weight: Number($("form-weight").value), value: Number($("form-value").value), status: $("form-status").value };
  try { await api(mode === "edit" ? `/api/packages?id=${encodeURIComponent(payload.id)}` : "/api/packages", { method: mode === "edit" ? "PUT" : "POST", body: JSON.stringify(payload) }); closePackageModal(); await loadDataset(); }
  catch (e) { showAlert("pkg-form-error", e.message, true); }
}
async function deletePackage(id) { if (!window.confirm(`Hapus paket ${id}?`)) return; try { await api(`/api/packages?id=${encodeURIComponent(id)}`, { method: "DELETE" }); await loadDataset(); } catch (e) { alert(e.message); } }
function onVehicleChange() { const option = $("opt-vehicle").selectedOptions[0]; $("opt-capacity").value = option.dataset.cap; $("dash-capacity").textContent = `${option.dataset.cap} kg`; $("dash-vehicle-meta").textContent = `Kendaraan: ${option.value}`; }
function packageRows(packages) { return packages.length ? packages.map((p) => `<tr><td>${esc(p.id)}</td><td>${esc(p.name)}</td><td>${esc(p.category)}</td><td>${fmt(p.weight)} kg</td><td>${fmt(p.value)}</td></tr>`).join("") : '<tr><td colspan="5" class="empty-cell">Tidak ada paket.</td></tr>'; }
async function runOptimization(event) {
  event.preventDefault(); clearAlert("opt-alert"); const button = $("btn-optimize"); button.disabled = true; button.textContent = "Menghitung…";
  try {
    const result = await api("/api/optimize", { method: "POST", body: JSON.stringify({ vehicle: $("opt-vehicle").value, capacity: Number($("opt-capacity").value), n: Number($("opt-n").value), algorithm: $("opt-algorithm").value }) });
    const utilization = result.capacity ? Math.round(result.totalWeight / result.capacity * 100) : 0;
    $("opt-res-weight").textContent = `${result.totalWeight} kg`; $("opt-res-cap-info").textContent = `dari ${result.capacity} kg kapasitas`;
    $("opt-res-value").textContent = fmt(result.maxValue); $("opt-res-alg").textContent = result.algorithm; $("opt-res-remaining").textContent = `${result.remainingCapacity} kg`; $("opt-res-util").textContent = `Utilisasi ${utilization}%`;
    $("opt-res-count").textContent = `${result.selectedCount} / ${result.processedCount}`; $("opt-res-time").textContent = `Waktu Go: ${result.durationMs.toFixed(6)} ms`;
    $("opt-progress-label").textContent = `${utilization}%`; $("opt-progress-detail").textContent = `${result.totalWeight} / ${result.capacity} kg`; $("opt-progress-bar").style.width = `${Math.min(100, utilization)}%`;
    $("opt-selected-body").innerHTML = packageRows(result.selectedPackages); $("opt-unselected-body").innerHTML = packageRows(result.unselectedPackages);
    $("opt-sel-badge").textContent = result.selectedPackages.length; $("opt-unsel-badge").textContent = result.unselectedPackages.length; $("opt-results-wrap").classList.remove("hidden");
    $("dash-capacity").textContent = `${result.capacity} kg`; $("dash-vehicle-meta").textContent = `Kendaraan: ${result.vehicle}`; $("dash-selected-weight").textContent = `${result.totalWeight} kg`; $("dash-selected-count").textContent = `${result.selectedCount} paket berhasil dimuat`; $("dash-max-value").textContent = fmt(result.maxValue);
    showAlert("opt-alert", "Optimasi selesai. Total berat terpilih tidak melebihi kapasitas."); await loadPackages();
  } catch (e) { showAlert("opt-alert", e.message, true); }
  finally { button.disabled = false; button.textContent = "Optimasi Sekarang"; }
}
async function runSingleCompare(mode) {
  clearAlert("cmp-single-alert"); const n = Number($("cmp-n").value), capacity = Number($("cmp-cap").value);
  try {
    const d = await api(`/api/compare?${new URLSearchParams({ n, capacity, mode })}`); $("cmp-single-result").classList.remove("hidden");
    $("cmp-iter-val").textContent = mode === "recursive" ? "—" : fmt(d.iterativeResult); $("cmp-iter-time").textContent = mode === "recursive" ? "Tidak dijalankan" : `${d.iterativeDurationMs.toFixed(6)} ms (Go)`;
    $("cmp-rec-val").textContent = mode === "iterative" ? "—" : fmt(d.recursiveResult); $("cmp-rec-time").textContent = mode === "iterative" ? "Tidak dijalankan" : `${d.recursiveDurationMs.toFixed(6)} ms (Go)`;
    $("cmp-proc-n").textContent = d.n; $("cmp-proc-cap").textContent = `Kapasitas: ${d.capacity} kg`;
    $("cmp-faster").textContent = mode === "both" ? d.faster : "Satu algoritma dijalankan"; $("cmp-match-status").textContent = mode === "both" ? (d.sameResult ? "Nilai maksimum kedua algoritma sama" : "Hasil berbeda, periksa implementasi") : "Waktu aktual dari server Go";
  } catch (e) { showAlert("cmp-single-alert", e.message, true); }
}
async function runBenchmark() {
  clearAlert("cmp-bench-alert"); const button = $("btn-benchmark"); button.disabled = true; button.textContent = "Mengukur…";
  try {
    const d = await api(`/api/benchmark?capacity=${encodeURIComponent($("cmp-cap").value)}`);
    $("bench-table-body").innerHTML = d.rows.map((r) => `<tr><td>${r.n}</td><td>${r.capacity} kg</td><td>${fmt(r.iterativeResult)}</td><td>${fmt(r.recursiveResult)}</td><td>${r.iterativeDurationMs.toFixed(6)}</td><td>${r.recursiveDurationMs.toFixed(6)}</td><td>${esc(r.faster)}</td></tr>`).join("");
    updateChart(d.rows); showAlert("cmp-bench-alert", "Pengukuran selesai. Waktu berasal dari eksekusi aktual fungsi Go dengan time.Now/time.Since; hasil dapat berubah antar perangkat dan pengulangan.");
  } catch (e) { showAlert("cmp-bench-alert", e.message, true); }
  finally { button.disabled = false; button.textContent = "Jalankan Pengujian (5, 10, 15, 20, 25)"; }
}
function updateChart(rows) {
  if (typeof Chart === "undefined") { showAlert("cmp-bench-alert", "Chart.js gagal dimuat; tabel tetap menampilkan hasil pengukuran.", true); return; }
  const data = { labels: rows.map((r) => r.n), datasets: [{ label: "Iteratif", data: rows.map((r) => r.iterativeDurationMs), borderColor: "#183a57", backgroundColor: "#183a57", tension: .25 }, { label: "Rekursif", data: rows.map((r) => r.recursiveDurationMs), borderColor: "#e58a2b", backgroundColor: "#e58a2b", tension: .25 }] };
  if (state.chart) { state.chart.data = data; state.chart.update(); return; }
  state.chart = new Chart($("runtime-chart"), { type: "line", data, options: { responsive: true, maintainAspectRatio: false, interaction: { mode: "index", intersect: false }, scales: { x: { title: { display: true, text: "Ukuran input (jumlah paket)" } }, y: { beginAtZero: true, title: { display: true, text: "Running time (ms)" } } } } });
}
window.addEventListener("DOMContentLoaded", loadDataset);
