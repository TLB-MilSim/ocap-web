import { Show, type JSX } from "solid-js";
import { useNavigate } from "@solidjs/router";

/**
 * The second bar of every TLB site (.tlb-sub in public/tlb/tlb-suite-bar.css),
 * with OCAP's name. On a page of its own, `page` names it and `backTitle`
 * describes the way back to the recordings. `top: 0` because OCAP scrolls
 * inside #root, which already starts below the TLB bar.
 */
export function SubHeader(props: { page?: string; backTitle?: string; name?: JSX.Element; note?: JSX.Element; children?: JSX.Element }) {
  const navigate = useNavigate();
  return (
    <header class="tlb-sub" style={{ top: "0" }}>
      <div class="tlb-sub-brand">
        <span class="tlb-sub-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9" /><path d="m10 8.5 5 3.5-5 3.5Z" /></svg>
        </span>
        {props.name ?? "OCAP"}
      </div>
      <Show when={props.page}>
        <nav class="tlb-sub-tabs" aria-label="OCAP">
          <button type="button" class="tlb-sub-tab" title={props.backTitle} onClick={() => navigate("/")}>Recordings</button>
          <span class="tlb-sub-tab" aria-current="page">{props.page}</span>
        </nav>
      </Show>
      <Show when={props.note}><span class="tlb-sub-note">{props.note}</span></Show>
      <div class="tlb-sub-right">{props.children}</div>
    </header>
  );
}
