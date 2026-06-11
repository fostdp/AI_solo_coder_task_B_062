var BoreholeTunerPanel = (function () {
    var API_BASE = window.location.origin;
    var state = null;

    function init(sharedState) {
        state = sharedState;
    }

    function fetchPredictions() {
        fetch(API_BASE + '/api/borehole-predictions')
            .then(function (r) { return r.json(); })
            .then(function (d) {
                state.predictions = d || [];
                render();
            })
            .catch(function () { });
    }

    function render() {
        var el = document.getElementById('pred-content');
        if (!el) return;
        var html = '';
        var preds = state.predictions;
        if (preds.length === 0) {
            html = '<div style="text-align:center;color:#667788;padding:20px;">暂无预测数据，系统每5分钟自动分析</div>';
        } else {
            html += '<div class="pred-summary">共 ' + preds.length + ' 个钻孔预测，';
            var atRisk = preds.filter(function (p) { return p.predicted_days_to_low < 7; }).length;
            html += '<span class="pred-risk">' + atRisk + ' 个即将进入低效期</span></div>';
            for (var i = 0; i < preds.length; i++) {
                var p = preds[i];
                var riskClass = p.predicted_days_to_low < 3 ? 'pred-critical' : (p.predicted_days_to_low < 7 ? 'pred-warning' : 'pred-normal');
                html += '<div class="pred-item ' + riskClass + '">' +
                    '<div class="pred-name">' + p.borehole_name + '</div>' +
                    '<div class="pred-details">' +
                    '<span>衰减率: ' + p.decay_rate.toFixed(4) + '/h</span>' +
                    '<span>预计低效: ' + p.predicted_days_to_low.toFixed(1) + '天</span>' +
                    '<span>当前浓度: ' + p.current_concentration.toFixed(1) + '%</span>' +
                    '<span>7天后: ' + p.predicted_concentration_7d.toFixed(1) + '%</span></div>';
                if (p.pressure_reallocated > 0) {
                    html += '<div class="pred-rec">' + p.recommendation + '</div>';
                }
                html += '</div>';
            }
        }
        el.innerHTML = html;
    }

    function onWSMessage(data) {
        state.predictions = data || [];
        if (!document.getElementById('prediction-panel').classList.contains('hidden')) {
            render();
        }
    }

    return {
        init: init,
        fetchPredictions: fetchPredictions,
        render: render,
        onWSMessage: onWSMessage
    };
})();
