import './style.css';
import * as App from '../wailsjs/go/main/App';

async function update() {
    const cpu = await App.GetCpuTemp();
    const gpu = await App.GetGpuTemp();

    document.getElementById("app").innerHTML =
        `CPU: ${cpu}<br>GPU: ${gpu}`;
}

setInterval(update, 1000);
update();