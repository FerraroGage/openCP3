// SignalRGB add-on for openCP3.
// Puts the cooler's screen on your SignalRGB layout as an 18 x 24 light panel and passes its colors to
// the app on this PC. Shapes in openCP3 pick up the color at their own spot on that panel.
import udp from "@SignalRGB/udp";

const COLS = 18, ROWS = 24, HOST = "127.0.0.1", PORT = 17631;
let socket = null;

export function Name() { return "openCP3"; }
export function Version() { return "2.0.0"; }
export function Type() { return "network"; }
export function Publisher() { return "openCP3"; }
export function Size() { return [COLS, ROWS]; }
export function DefaultPosition() { return [50, 50]; }
export function DefaultScale() { return 2.0; }
export function SubdeviceController() { return false; }
export function ControllableParameters() {
	return [
		{ "property": "LightingMode", "group": "settings", "label": "Lighting Mode", "type": "combobox", "values": ["Canvas", "Forced"], "default": "Canvas" },
		{ "property": "forcedColor", "group": "settings", "label": "Forced Color", "min": "0", "max": "360", "type": "color", "default": "#ffc400" },
	];
}
/* global LightingMode:readonly, forcedColor:readonly */

const names = [], positions = [];
for (let y = 0; y < ROWS; y++) {
	for (let x = 0; x < COLS; x++) {
		names.push("Row " + (y + 1) + ", light " + (x + 1));
		positions.push([x, y]);
	}
}
export function LedNames() { return names; }
export function LedPositions() { return positions; }

export function Initialize() {
	device.setName("openCP3 cooler screen");
	device.setSize([COLS, ROWS]);
	device.setControllableLeds(names, positions);
	device.setFrameRateTarget(15);
	socket = udp.createSocket();
}

export function Render() { send(false); }
export function Shutdown() {
	send(true);
	socket.close();
	socket = null;
}

function forced() {
	const m = /^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(forcedColor);
	return m ? [parseInt(m[1], 16), parseInt(m[2], 16), parseInt(m[3], 16)] : [0, 0, 0];
}

function send(off) {
	const packet = [0x43, 0x53, 0x32, COLS, ROWS]; // "CS2", then width and height
	const all = off ? [0, 0, 0] : LightingMode === "Forced" ? forced() : null;
	for (const [x, y] of positions) {
		const c = all || device.color(x, y);
		packet.push(c[0], c[1], c[2]);
	}
	if (socket) { socket.write(packet, HOST, PORT); }
}

class CoolerScreen {
	constructor() {
		this.id = "opencp3-screen";
		this.name = "openCP3 cooler screen";
		this.announced = false;
	}
	update() {
		if (!this.announced) {
			this.announced = true;
			service.updateController(this);
			service.announceController(this);
		}
	}
}

export function DiscoveryService() {
	this.IconUrl = "";
	this.Initialize = function () {};
	this.Update = function () {
		if (service.getController("opencp3-screen") === undefined) {
			service.addController(new CoolerScreen());
		}
		for (const c of service.controllers) { c.obj.update(); }
	};
	this.Discovered = function () {};
}
