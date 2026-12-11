const $ = (selector) => document.querySelector(selector);
const state = { rows: [], chartRows: [], chartMode: 'iterative', validCount: 0, chart: null, datasetReady: false };
const nf = new Intl.NumberFormat('id-ID');

function formatMs(ms) {
  if (!Number.isFinite(ms)) return '—';
  if (ms === 0) return '0 ms';
  if (ms >= 1) return `${ms.toFixed(2)} ms`;
  if (ms >= 0.01) return `${ms.toFixed(3)} ms`;
  if (ms >= 0.0001) return `${ms.toFixed(4)} ms`;
  return `${ms.toFixed(6)} ms`;
}
function prettyTime(ns) {
  return formatMs(ns / 1_000_000);
}
async function api(path, body) {
  const response = await fetch(path, body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {});
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || 'Permintaan gagal.');
  return data;
}
function setMessage(el, message = '') { el.textContent = message; }
function syncStats(n, capacity) {
  $('#stat-n').textContent = n ? nf.format(n) : '—';
  $('#stat-capacity').textContent = capacity ? nf.format(capacity) : '—';
}
function updateRecursiveHint() {
  const mode = $('#algorithm').value;
  const n = Number($('#n-input').value);
  $('#recursive-warning').classList.toggle('hidden', mode === 'iterative');
  $('#recursive-warning').textContent = `Rekursif tanpa memoization dibatasi hingga 30 paket${n > 30 ? `. Ukuran ${n} melampaui batas.` : '. Ukuran mendekati batas dapat berjalan jauh lebih lama.'}`;
}
function renderDataset(data) {
  state.validCount = data.validCount || 0;
  state.datasetReady = !data.error;
  $('#valid-count').textContent = nf.format(data.validCount || 0);
  $('#invalid-count').textContent = nf.format(data.invalidCount || 0);
  $('#dataset-meta').textContent = `${nf.format(data.validCount || 0)} data valid · ${nf.format(data.invalidCount || 0)} data invalid`;
  $('#dataset-file').textContent = data.filename || '—';
  $('#mapping-note').textContent = data.mapping || 'Pemetaan kolom tidak tersedia.';
  const body = $('#preview-body'); body.replaceChildren();
  (data.preview || []).forEach(item => {
    const tr = document.createElement('tr');
    [item.no, item.weight, item.value].forEach(value => { const td = document.createElement('td'); td.textContent = nf.format(value); tr.append(td); });
    body.append(tr);
  });
  if (!body.children.length) body.innerHTML = '<tr><td colspan="3" class="empty">Tidak ada baris preview.</td></tr>';
  const error = $('#dataset-error');
  if (data.error) { error.textContent = data.error; error.classList.remove('hidden'); }
  else error.classList.add('hidden');
  $('#run-form button[type="submit"]').disabled = !state.datasetReady;
  $('#benchmark-button').disabled = !state.datasetReady;
}
function resultCard(label, result, time) {
  const div = document.createElement('div'); div.className = 'result-item';
  div.innerHTML = `<span>${label}</span><strong>${nf.format(result)} poin</strong><small>Waktu backend: ${prettyTime(time)}</small>`;
  return div;
}
function showResult(data, title) {
  const box = $('#result-cards'); box.replaceChildren();
  $('#result-title').textContent = title;
  $('#result-n').textContent = `n = ${nf.format(data.n)} · W = ${nf.format(data.capacity)}`;
  if ('iterativeResult' in data) {
    box.append(resultCard('Nilai maksimum · Iteratif', data.iterativeResult, data.iterativeTime));
    box.append(resultCard('Nilai maksimum · Rekursif', data.recursiveResult, data.recursiveTime));
  } else box.append(resultCard('Nilai maksimum', data.result, data.runningTime));
  $('#result-section').classList.remove('hidden');
  $('#result-section').scrollIntoView({ behavior: 'smooth', block: 'nearest' });
}
function renderRows() {
  const body = $('#comparison-body'); body.replaceChildren();
  state.rows.forEach(row => {
    const tr = document.createElement('tr');
    [nf.format(row.n), nf.format(row.capacity), nf.format(row.iterativeResult), prettyTime(row.iterativeTime), nf.format(row.recursiveResult), prettyTime(row.recursiveTime)].forEach(value => { const td = document.createElement('td'); td.textContent = value; tr.append(td); });
    body.append(tr);
  });
  if (!state.rows.length) body.innerHTML = '<tr><td colspan="6" class="empty">Belum ada hasil perbandingan.</td></tr>';
  drawChart();
}
function drawChart() {
  const empty = $('#chart-empty');
  const mode = state.chartMode;
  const sourceRows = state.chartRows.filter(row => mode === 'compare'
    ? Number.isFinite(row.iterativeTime) || Number.isFinite(row.recursiveTime)
    : Number.isFinite(mode === 'iterative' ? row.iterativeTime : row.recursiveTime));
  if (!sourceRows.length) {
    empty.textContent = mode === 'compare' ? 'Jalankan perbandingan atau benchmark untuk menampilkan grafik.' : `Jalankan algoritma ${mode === 'iterative' ? 'Iteratif' : 'Rekursif'} untuk menampilkan grafik.`;
    empty.classList.remove('hidden');
    if (state.chart) { state.chart.destroy(); state.chart = null; }
    return;
  }
  empty.classList.add('hidden');
  // Combine repeated measurements only when they share the same n category.
  // The plotted value is the mean of actual backend timings for that n.
  const grouped = new Map();
  sourceRows.forEach(row => {
    let group = grouped.get(row.n);
    if (!group) {
      group = { n: row.n, iterativeSum: 0, iterativeCount: 0, recursiveSum: 0, recursiveCount: 0 };
      grouped.set(row.n, group);
    }
    if (Number.isFinite(row.iterativeTime)) { group.iterativeSum += row.iterativeTime; group.iterativeCount++; }
    if (Number.isFinite(row.recursiveTime)) { group.recursiveSum += row.recursiveTime; group.recursiveCount++; }
  });
  const rows = [...grouped.values()].sort((a, b) => a.n - b.n).map(group => ({
    n: group.n,
    iterativeCount: group.iterativeCount,
    recursiveCount: group.recursiveCount,
    iterativeTime: group.iterativeCount ? group.iterativeSum / group.iterativeCount : null,
    recursiveTime: group.recursiveCount ? group.recursiveSum / group.recursiveCount : null
  }));
  const iterative = rows.map(row => Number.isFinite(row.iterativeTime) ? row.iterativeTime : null);
  const recursive = rows.map(row => Number.isFinite(row.recursiveTime) ? row.recursiveTime : null);
  const datasets = [];
  if ((mode === 'iterative' || mode === 'compare') && iterative.some(Number.isFinite)) datasets.push({ label: 'Iteratif', data: iterative, measurementCounts: rows.map(row => row.iterativeCount), borderColor: '#356b9f', backgroundColor: '#356b9f', tension: .25, pointRadius: 4, spanGaps: true });
  if ((mode === 'recursive' || mode === 'compare') && recursive.some(Number.isFinite)) datasets.push({ label: 'Rekursif', data: recursive, measurementCounts: rows.map(row => row.recursiveCount), borderColor: '#ef8b45', backgroundColor: '#ef8b45', tension: .25, pointRadius: 4, spanGaps: true });
  const positiveTimes = datasets.flatMap(dataset => dataset.data).filter(value => Number.isFinite(value) && value > 0);
  const minPositive = positiveTimes.length ? Math.min(...positiveTimes) : 1;
  $('#chart-unit').textContent = 'Skala log · ms';
  // A log axis cannot represent zero duration; use the smallest positive tick for drawing,
  // while the tooltip continues to report the exact backend duration.
  const chartDatasets = datasets.map(dataset => ({ ...dataset, rawData: dataset.data, data: dataset.data.map(value => value === 0 ? minPositive : value) }));
  if (state.chart) state.chart.destroy();
  state.chart = new Chart($('#runtime-chart'), {
    type: 'line',
    data: { labels: rows.map(row => row.n), datasets: chartDatasets },
    options: { responsive: true, maintainAspectRatio: false, layout: { padding: { left: 16 } }, interaction: { mode: 'index', intersect: false }, plugins: { legend: { position: 'bottom', labels: { usePointStyle: true, boxWidth: 7, font: { family: 'DM Sans', size: 11 } } }, tooltip: { callbacks: { label: ctx => {
      const count = ctx.dataset.measurementCounts[ctx.dataIndex];
      const raw = ctx.dataset.rawData ? ctx.dataset.rawData[ctx.dataIndex] : ctx.raw;
      return `${ctx.dataset.label} (rata-rata ${count} pengujian): ${prettyTime(raw)}`;
    } } } }, scales: { x: { title: { display: true, text: 'Ukuran input (n)' }, grid: { display: true, color: '#e6ebf0' }, ticks: { autoSkip: true, maxRotation: 0 } }, y: { type: 'logarithmic', title: { display: true, text: 'Running time (skala log, ms)' }, grid: { display: true, color: '#e6ebf0' }, afterBuildTicks: scale => {
      if (!Number.isFinite(scale.min) || !Number.isFinite(scale.max) || scale.min <= 0 || scale.max <= scale.min) return;
      const minLog = Math.log10(scale.min);
      const maxLog = Math.log10(scale.max);
      const steps = 7;
      scale.ticks = Array.from({ length: steps + 1 }, (_, i) => ({ value: Math.pow(10, minLog + ((maxLog - minLog) * i) / steps) }));
    }, ticks: { autoSkip: false, padding: 10, callback: value => formatMs(Number(value) / 1_000_000) } } } }
  });
}
async function loadDataset() {
  try { renderDataset(await api('/api/dataset')); }
  catch (error) { renderDataset({ validCount: 0, invalidCount: 0, error: error.message, preview: [] }); }
}

$('#algorithm').addEventListener('change', () => {
  updateRecursiveHint();
  state.chartMode = $('#algorithm').value;
  drawChart();
});
$('#n-input').addEventListener('input', updateRecursiveHint);
document.querySelectorAll('[data-size]').forEach(button => button.addEventListener('click', () => { $('#n-input').value = button.dataset.size; updateRecursiveHint(); }));
$('#run-form').addEventListener('submit', async event => {
  event.preventDefault(); const msg = $('#run-message'); setMessage(msg);
  const n = Number($('#n-input').value), capacity = Number($('#capacity-input').value), mode = $('#algorithm').value;
  syncStats(n, capacity);
  if (!Number.isInteger(n) || n <= 0) return setMessage(msg, 'Jumlah paket n harus bilangan bulat lebih dari 0.');
  if (n > state.validCount) return setMessage(msg, `n tidak boleh melebihi ${nf.format(state.validCount)} data valid.`);
  if (!Number.isInteger(capacity) || capacity <= 0) return setMessage(msg, 'Batas waktu total harus bilangan bulat menit lebih dari 0.');
  if (mode === 'recursive' && n > 30) return setMessage(msg, 'Ukuran rekursif terlalu besar. Batas aplikasi adalah 30 paket.');
  const button = event.submitter; button.disabled = true;
  try {
    const route = { iterative: '/api/knapsack/iterative', recursive: '/api/knapsack/recursive', compare: '/api/knapsack/compare' }[mode];
    const data = await api(route, { n, capacity });
    if (mode === 'compare') {
      showResult(data, 'Perbandingan algoritma');
      state.rows.push(data); state.chartRows.push(data); renderRows();
    } else {
      showResult(data, mode === 'iterative' ? 'Algoritma iteratif' : 'Algoritma rekursif');
      state.chartRows.push({ n, capacity, iterativeTime: mode === 'iterative' ? data.runningTime : null, recursiveTime: mode === 'recursive' ? data.runningTime : null });
      drawChart();
    }
  } catch (error) { setMessage(msg, error.message); }
  finally { button.disabled = !state.datasetReady; }
});
$('#benchmark-button').addEventListener('click', async event => {
  const msg = $('#benchmark-message'); setMessage(msg);
  const sizes = $('#sizes-input').value.split(',').map(value => Number(value.trim()));
  if (!sizes.length || sizes.some(n => !Number.isInteger(n) || n <= 0)) return setMessage(msg, 'Masukkan ukuran n berupa bilangan bulat positif, dipisahkan koma.');
  if (sizes.some(n => n > state.validCount)) return setMessage(msg, `Setiap n tidak boleh melebihi ${nf.format(state.validCount)} data valid.`);
  if (sizes.some(n => n > 30)) return setMessage(msg, 'Benchmark menjalankan rekursif tanpa memoization. Batas setiap ukuran adalah 30 paket.');
  const capacity = Number($('#capacity-input').value);
  if (!Number.isInteger(capacity) || capacity <= 0) return setMessage(msg, 'Batas waktu total harus bilangan bulat menit lebih dari 0.');
  const button = event.currentTarget; button.disabled = true; button.textContent = 'Menjalankan…'; syncStats(Math.max(...sizes), capacity);
  try { const data = await api('/api/knapsack/benchmark', { sizes, capacity }); state.rows.push(...data.results); state.chartRows.push(...data.results); renderRows(); setMessage(msg, `${data.results.length} pengujian selesai dengan waktu aktual backend Go.`); }
  catch (error) { setMessage(msg, error.message); }
  finally { button.disabled = !state.datasetReady; button.textContent = 'Jalankan Perbandingan'; }
});
$('#reset-button').addEventListener('click', () => { state.rows = []; state.chartRows = []; renderRows(); setMessage($('#benchmark-message'), 'Hasil perbandingan direset.'); });
loadDataset(); updateRecursiveHint();
