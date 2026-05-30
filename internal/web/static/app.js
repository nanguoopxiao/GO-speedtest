(function () {
  const $ = (id) => document.getElementById(id);
  const state = {
    speedtest: null,
    data: null,
    running: false,
  };

  function format(value, digits) {
    const number = Number(value);
    if (!Number.isFinite(number)) return "0.00";
    if (number < 10) return number.toFixed(digits || 2);
    if (number < 100) return number.toFixed(1);
    return number.toFixed(0);
  }

  function setProgress(id, value) {
    const bar = $(id);
    if (!bar) return;
    const width = Math.max(0, Math.min(1, Number(value) || 0)) * 100;
    bar.style.width = width + "%";
  }

  function updateStatus(data) {
    state.data = data;
    $("clientIp").textContent = data.clientIp || "-";
    $("downloadValue").textContent = format(data.dlStatus, 2);
    $("uploadValue").textContent = format(data.ulStatus, 2);
    $("pingValue").textContent = format(data.pingStatus, 2);
    $("jitterValue").textContent = format(data.jitterStatus, 2);
    setProgress("downloadProgress", data.dlProgress);
    setProgress("uploadProgress", data.ulProgress);
    setProgress("pingProgress", data.pingProgress);
  }

  // 同步按钮和状态文案，避免测速运行态与 UI 显示不一致。
  function setRunning(running) {
    state.running = running;
    const button = $("startButton");
    button.classList.toggle("is-running", running);
    button.textContent = running ? "停止测速" : "开始测速";
    $("statusText").textContent = running ? "测速中" : "待开始";
  }

  // 创建一次新的 LibreSpeed 实例，并把后端接口映射到 Go API。
  function createSpeedtest() {
    const speedtest = new Speedtest();
    speedtest.setParameter("url_dl", "/api/v1/download");
    speedtest.setParameter("url_ul", "/api/v1/upload");
    speedtest.setParameter("url_ping", "/api/v1/ping");
    speedtest.setParameter("url_getIp", "/api/v1/ip");
    speedtest.setParameter("url_telemetry", "/api/v1/results");
    speedtest.setParameter("telemetry_level", "basic");
    speedtest.setParameter("getIp_ispInfo", false);
    speedtest.setParameter("test_order", "IP_D_U_P");
    speedtest.setParameter("time_dl_max", 5);
    speedtest.setParameter("time_ul_max", 5);
    return speedtest;
  }

  // 新一轮测速开始前隐藏旧结果链接。
  function resetResultLink() {
    const link = $("resultLink");
    link.hidden = true;
    link.removeAttribute("href");
  }

  // 启动完整测速流程；测试完成并成功落库后显示可分享结果页链接。
  function start() {
    resetResultLink();
    state.speedtest = createSpeedtest();
    state.speedtest.onupdate = updateStatus;
    state.speedtest.onend = function (aborted) {
      setRunning(false);
      $("statusText").textContent = aborted ? "已停止" : "测速完成";
      if (!aborted && state.data && state.data.testId) {
        const link = $("resultLink");
        link.href = "/result/" + encodeURIComponent(state.data.testId);
        link.hidden = false;
        fetchLatest();
      }
    };
    setRunning(true);
    state.speedtest.start();
  }

  // 用户手动停止时只终止当前 worker，不清空已展示的最后一次采样值。
  function stop() {
    if (state.speedtest) state.speedtest.abort();
    setRunning(false);
  }

  // 刷新首页近期结果；接口不可用时保持静默，测速主流程不受影响。
  async function fetchLatest() {
    const list = $("latestResults");
    if (!list) return;
    try {
      const response = await fetch("/api/v1/results?limit=8", { cache: "no-store" });
      if (!response.ok) return;
      const rows = await response.json();
      list.innerHTML = rows
        .map(function (row) {
          return (
            '<a class="result-row" href="/result/' +
            encodeURIComponent(row.id) +
            '"><span>' +
            new Date(row.timestamp).toLocaleString() +
            "</span><strong>" +
            format(row.download, 2) +
            " Mbps</strong><strong>" +
            format(row.upload, 2) +
            " Mbps</strong></a>"
          );
        })
        .join("");
    } catch (err) {}
  }

  window.addEventListener("DOMContentLoaded", function () {
    $("startButton").addEventListener("click", function () {
      if (state.running) stop();
      else start();
    });
    fetchLatest();
    start();
  });
})();
