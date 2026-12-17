import "./view.css";
import Alpine from "alpinejs";
import focus from "@alpinejs/focus";
import htmx from "htmx.org";
import "htmx.org/dist/ext/hx-sse";

declare global {
    interface Window {
        htmx: typeof htmx;
        Alpine: typeof Alpine;
    }
}

Alpine.plugin(focus);

window.htmx = htmx;
window.Alpine = Alpine;

Alpine.start();
