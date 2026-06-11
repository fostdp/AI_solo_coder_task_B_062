var EmergencySimulatorPanel = (function () {
    var state = null;

    function init(sharedState) {
        state = sharedState;
    }

    function onWSMessage(msgType, data) {
        if (!document.getElementById('emergency-panel').classList.contains('hidden')) {
            EmergencyPanel.fetchScenarios();
        }
    }

    return {
        init: init,
        onWSMessage: onWSMessage
    };
})();
