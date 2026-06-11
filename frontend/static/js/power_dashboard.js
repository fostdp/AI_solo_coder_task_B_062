var PowerDashboard = (function () {
    var API_BASE = window.location.origin;
    var state = null;

    function init(st) {
        state = st;
    }

    function update(data) {
        updateGauges(data);
        updateStationList(data);
    }

    function updateGauges(data) {
        drawGauge('gauge-power', data.total_current_power_kw || 0, 7500, 'kW', '当前发电功率');
        drawGauge('gauge-energy', data.total_daily_energy_kwh || 0, 180000, 'kWh', '日累计发电量');
        var flowEl = document.getElementById('power-flow-value');
        var concEl = document.getElementById('power-conc-value');
        if (flowEl) flowEl.textContent = (data.total_available_flow || 0).toFixed(1);
        if (concEl) concEl.textContent = (data.avg_concentration || 0).toFixed(1);
    }

    function drawGauge(canvasId, value, maxVal, unit, label) {
        var c = document.getElementById(canvasId);
        if (!c) return;
        var cctx = c.getContext('2d');
        var dpr = window.devicePixelRatio;
        c.width = c.clientWidth * dpr;
        c.height = c.clientHeight * dpr;
        cctx.setTransform(dpr, 0, 0, dpr, 0, 0);
        var w = c.clientWidth;
        var h = c.clientHeight;
        var cx = w / 2;
        var cy = h * 0.6;
        var radius = Math.min(w, h) * 0.38;
        var startAngle = Math.PI * 0.75;
        var endAngle = Math.PI * 2.25;
        var totalAngle = endAngle - startAngle;

        cctx.clearRect(0, 0, w, h);

        cctx.beginPath();
        cctx.arc(cx, cy, radius, startAngle, endAngle);
        cctx.strokeStyle = 'rgba(30,58,95,0.5)';
        cctx.lineWidth = 12;
        cctx.lineCap = 'round';
        cctx.stroke();

        var pct = Math.min(value / maxVal, 1);
        var valueAngle = startAngle + totalAngle * pct;
        var color = '#00e676';
        if (pct < 0.3) color = '#f44336';
        else if (pct < 0.6) color = '#ffc107';
        cctx.beginPath();
        cctx.arc(cx, cy, radius, startAngle, valueAngle);
        cctx.strokeStyle = color;
        cctx.lineWidth = 12;
        cctx.lineCap = 'round';
        cctx.stroke();

        cctx.beginPath();
        cctx.arc(cx, cy, radius, startAngle, valueAngle);
        cctx.strokeStyle = PipeNetwork.hexToRgba(color, 0.3);
        cctx.lineWidth = 20;
        cctx.stroke();

        cctx.fillStyle = '#e0e6ed';
        cctx.font = 'bold ' + (radius * 0.45) + 'px sans-serif';
        cctx.textAlign = 'center';
        cctx.textBaseline = 'middle';
        cctx.fillText(value.toFixed(0), cx, cy - 5);
        cctx.fillStyle = '#667788';
        cctx.font = (radius * 0.2) + 'px sans-serif';
        cctx.fillText(unit, cx, cy + radius * 0.25);

        cctx.fillStyle = '#8899aa';
        cctx.font = '12px sans-serif';
        cctx.fillText(label, cx, h - 8);
    }

    function updateStationList(data) {
        var listEl = document.getElementById('power-station-list');
        if (!listEl || !data.stations) return;
        var html = '';
        for (var i = 0; i < data.stations.length; i++) {
            var s = data.stations[i];
            var ratio = (s.utilization_ratio * 100).toFixed(1);
            var barColor = PipeNetwork.scoreColor(s.utilization_ratio);
            html += '<div class="power-station-item">' +
                '<div class="ps-name">' + s.name + '</div>' +
                '<div class="ps-bar"><div class="ps-bar-fill" style="width:' + ratio + '%;background:' + barColor + '"></div></div>' +
                '<div class="ps-stats">' +
                '<span>' + s.current_power_kw.toFixed(0) + ' / ' + s.rated_power_kw.toFixed(0) + ' kW</span>' +
                '<span>日发电 ' + s.daily_energy_kwh.toFixed(0) + ' kWh</span></div></div>';
        }
        listEl.innerHTML = html;
    }

    function fetchAndRender() {
        fetch(API_BASE + '/api/power/summary')
            .then(function (r) { return r.json(); })
            .then(function (d) { update(d); })
            .catch(function () {});
    }

    return {
        init: init,
        update: update,
        fetchAndRender: fetchAndRender
    };
})();
