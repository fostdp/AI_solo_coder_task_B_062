var GasPowerLinkerPanel = (function () {
    var state = null;

    function init(sharedState) {
        state = sharedState;
    }

    function onWSMessage(data) {
        state.powerSummary = data;
        var kpiEl = document.getElementById('kpi-power-kw');
        if (kpiEl) {
            kpiEl.textContent = (data.total_current_power_kw || 0).toFixed(0);
        }
        if (!document.getElementById('power-panel').classList.contains('hidden')) {
            PowerDashboard.update(data);
        }
    }

    return {
        init: init,
        onWSMessage: onWSMessage
    };
})();
