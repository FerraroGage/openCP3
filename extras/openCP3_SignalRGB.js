// SignalRGB add-on for openCP3.
// Adds a 6x8 "openCP3" device to your SignalRGB layout and passes its colors to the app on this PC.
import udp from "@SignalRGB/udp";

const COLS = 6, ROWS = 8, HOST = "127.0.0.1", PORT = 17631;
let socket = null;

export function Name() { return "openCP3"; }
export function Version() { return "1.0.0"; }
export function Type() { return "network"; }
export function Publisher() { return "openCP3"; }
export function Size() { return [COLS, ROWS]; }
export function DefaultPosition() { return [50, 50]; }
export function DefaultScale() { return 4.0; }
export function SubdeviceController() { return false; }
export function ControllableParameters() { return []; }

const names = [], positions = [];
for (let y = 0; y < ROWS; y++) {
	for (let x = 0; x < COLS; x++) {
		names.push("Pixel " + (y * COLS + x + 1));
		positions.push([x, y]);
	}
}
export function LedNames() { return names; }
export function LedPositions() { return positions; }

export function Initialize() {
	device.setName("openCP3");
	device.setSize([COLS, ROWS]);
	device.setControllableLeds(names, positions);
	device.setFrameRateTarget(15);
	socket = udp.createSocket();
	socket.connect(HOST, PORT);
}

export function Render() { send(false); }
export function Shutdown() { send(true); }

function send(off) {
	if (!socket) { return; }
	const packet = [0x43, 0x53, 0x31]; // "CS1"
	for (const [x, y] of positions) {
		const c = off ? [0, 0, 0] : device.color(x, y);
		packet.push(c[0], c[1], c[2]);
	}
	socket.send(packet);
}

class CoolerScreenDevice {
	constructor() {
		this.id = "opencp3-local";
		this.name = "openCP3";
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
		if (service.getController("opencp3-local") === undefined) {
			service.addController(new CoolerScreenDevice());
		}
		for (const c of service.controllers) { c.obj.update(); }
	};
	this.Discovered = function () {};
	this.Removal = function () {};
	this.Shutdown = function () {};
}
