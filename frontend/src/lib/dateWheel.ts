/**
 * Mouse-wheel stepping for every <input type="date"> in the app: while a date
 * input has focus (the user clicked into it) and the pointer is over it, the
 * wheel moves the date one day per notch, down = earlier, and the page does
 * not scroll. Once the input loses focus the wheel scrolls the page again.
 *
 * Browsers do not expose which segment (day, month, year) of a native date
 * input is selected, so the wheel always steps by days.
 */

// A mouse wheel notch is about 100 px (Chrome on Windows), usually one event
// per notch, sometimes several notches merged into one event: count notches,
// at least one per event. Trackpads send many small deltas; those are added up
// until they make a step, so one swipe does not race through weeks.
const PIXELS_PER_NOTCH = 100;
const PIXELS_PER_STEP = 50;

let accumulated = 0;

function shiftDay(isoDay: string, days: number): string | null {
	const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(isoDay);
	if (!match) return null;
	// Calendar arithmetic in UTC, so no daylight-saving change can skip a day.
	const date = new Date(Date.UTC(Number(match[1]), Number(match[2]) - 1, Number(match[3]) + days));
	return date.toISOString().slice(0, 10);
}

function handleWheel(event: WheelEvent) {
	const input = event.target;
	if (!(input instanceof HTMLInputElement) || input.type !== 'date') return;
	if (document.activeElement !== input || input.disabled || input.readOnly) return;
	if (!input.value) return;

	event.preventDefault();

	const delta =
		event.deltaMode === WheelEvent.DOM_DELTA_PIXEL ? event.deltaY : event.deltaY * PIXELS_PER_NOTCH;
	let steps: number;
	if (Math.abs(delta) >= PIXELS_PER_STEP) {
		steps = Math.sign(delta) * Math.max(1, Math.round(Math.abs(delta) / PIXELS_PER_NOTCH));
		accumulated = 0;
	} else {
		accumulated += delta;
		steps = Math.trunc(accumulated / PIXELS_PER_STEP);
		if (steps === 0) return;
		accumulated -= steps * PIXELS_PER_STEP;
	}

	let next = shiftDay(input.value, -steps);
	if (!next) return;
	// ISO days compare correctly as strings.
	if (input.min && next < input.min) next = input.min;
	if (input.max && next > input.max) next = input.max;
	if (next === input.value) return;

	input.value = next;
	// Let bind:value and onchange handlers see the new date like a typed one.
	input.dispatchEvent(new Event('input', { bubbles: true }));
	input.dispatchEvent(new Event('change', { bubbles: true }));
}

function resetAccumulator() {
	accumulated = 0;
}

/** Installs the handler on the document; returns a function that removes it. */
export function enableDateWheel(): () => void {
	// Not passive: preventDefault has to stop the page from scrolling.
	document.addEventListener('wheel', handleWheel, { passive: false });
	document.addEventListener('focusin', resetAccumulator);
	return () => {
		document.removeEventListener('wheel', handleWheel);
		document.removeEventListener('focusin', resetAccumulator);
	};
}
