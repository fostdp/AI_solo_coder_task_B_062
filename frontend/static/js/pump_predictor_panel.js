var PumpPredictorPanel = (function () {
    var API_BASE = window.location.origin;
    var state = null;

    function init(sharedState) {
        state = sharedState;
    }

    function fetchRULPredictions() {
        fetch(API_BASE + '/api/pump-rul-predictions')
            .then(function (r) { return r.json(); })
            .then(function (d) {
                state.rulPredictions = d || [];
                render();
            })
            .catch(function () { });
    }

    function render() {
        var el = document.getElementById('maint-content');
        if (!el) return;
        var html = '';
        var preds = state.rulPredictions;
        if (preds.length === 0) {
            html = '<div style="text-align:center;color:#667788;padding:20px;">暂无维护预测数据，系统每5分钟自动分析</div>';
        } else {
            var byStation = {};
            for (var i = 0; i < preds.length; i++) {
                var p = preds[i];
                if (!byStation[p.pump_station_name]) byStation[p.pump_station_name] = [];
                byStation[p.pump_station_name].push(p);
            }
            var keys = Object.keys(byStation);
            for (var ki = 0; ki < keys.length; ki++) {
                var comps = byStation[keys[ki]];
                html += '<div class="maint-station"><h4>' + keys[ki] + '</h4>';
                for (var ci = 0; ci < comps.length; ci++) {
                    var c = comps[ci];
                    var healthPct = (c.health_score * 100).toFixed(0);
                    var barColor = c.risk_level === 'high' ? '#f44336' : (c.risk_level === 'medium' ? '#ffc107' : '#00e676');
                    html += '<div class="maint-component">' +
                        '<div class="maint-comp-header">' +
                        '<span class="maint-comp-name">' + c.component_name + '</span>' +
                        '<span class="maint-urgency">紧急度: ' + c.maintenance_urgency + '/10</span></div>' +
                        '<div class="maint-health-bar"><div class="maint-health-fill" style="width:' + healthPct + '%;background:' + barColor + '"></div></div>' +
                        '<div class="maint-stats">' +
                        '<span>健康度: ' + healthPct + '%</span>' +
                        '<span>剩余寿命: ' + c.remaining_useful_life_hours.toFixed(0) + 'h</span>' +
                        '<span class="maint-risk ' + c.risk_level + '">' + c.risk_level + '</span></div>' +
                        '<div class="maint-rec">' + c.recommendation + '</div></div>';
                }
                html += '</div>';
            }
        }
        el.innerHTML = html;
    }

    function onWSMessage(data) {
        state.rulPredictions = data || [];
        if (!document.getElementById('maintenance-panel').classList.contains('hidden')) {
            render();
        }
    }

    return {
        init: init,
        fetchRULPredictions: fetchRULPredictions,
        render: render,
        onWSMessage: onWSMessage
    };
})();
