import { useEffect, useId, useRef } from "react";
import { CUSTOMER_COLOR, PARTNER_COLORS } from "../domain/colors.ts";

// The demo story as a transit map (design/concepts/transit-map/landing.html): Mira spends 100 LT at
// Larkspur Books, 70 issued by Kettle & Fern, 15 by Larkspur, 15 by Ninefold Bakery. Line thickness
// is the amount; dashed lines are the debts the contract records back to Larkspur. Text styles are
// in src/pages/Landing.css (.tmap).
const KF = PARTNER_COLORS[0] ?? "#00875A";
const LB = PARTNER_COLORS[1] ?? "#2453D6";
const NB = PARTNER_COLORS[2] ?? "#E07800";
const MIRA = CUSTOMER_COLOR;
const RIDE_MS = 2200;

const DESCRIPTION =
  "Example: Mira spends 100 LT at Larkspur Books: 70 LT issued by Kettle & Fern, 15 by Larkspur Books, 15 by Ninefold Bakery. Dashed lines run back: Kettle & Fern owes Larkspur Books 70 RUB, Ninefold Bakery owes Larkspur Books 15 RUB.";

/**
 * Wide map on desktop, tall map below 700 px (CSS picks one). One LT token rides the Kettle & Fern
 * line through Mira to Larkspur Books once, when the map scrolls into view. The resting state is in
 * the markup, so without JS or under reduced motion nothing moves.
 */
export function TransitMap() {
  const root = useRef<HTMLDivElement>(null);
  const wideId = useId();
  const tallId = useId();

  useEffect(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const svg = [...(root.current?.querySelectorAll("svg") ?? [])].find(
      (el) => el.getClientRects().length > 0,
    );
    const route = svg?.querySelector<SVGPathElement>(".tmap-route");
    const token = svg?.querySelector<SVGGElement>(".tmap-token");
    if (!svg || !route || !token) return;

    const rest = token.getAttribute("transform");
    const length = route.getTotalLength();
    const place = (t: number) => {
      const p = route.getPointAtLength(length * t);
      token.setAttribute("transform", `translate(${p.x} ${p.y})`);
    };
    const ease = (t: number) => (t < 0.5 ? 2 * t * t : 1 - (-2 * t + 2) ** 2 / 2);
    let frame = 0;
    let start: number | undefined;
    const step = (now: number) => {
      start ??= now;
      const t = Math.min((now - start) / RIDE_MS, 1);
      place(ease(t));
      if (t < 1) frame = requestAnimationFrame(step);
    };

    // The token stays at rest until the map's edge scrolls in, waits at Kettle & Fern, and rides
    // once when most of the map is in view.
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[entries.length - 1];
        if (!entry?.isIntersecting) return;
        place(0);
        if (entry.intersectionRatio < 0.6) return;
        observer.disconnect();
        frame = requestAnimationFrame(step);
      },
      { threshold: [0, 0.6] },
    );
    observer.observe(svg);
    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
      if (rest) token.setAttribute("transform", rest);
    };
  }, []);

  return (
    <div className="tmap" ref={root}>
      <svg className="tmap-wide" viewBox="56 14 600 552" role="img" aria-labelledby={wideId}>
        <title id={wideId}>{DESCRIPTION}</title>
        <g fill="none" strokeLinejoin="round">
          <path
            d="M620 270V84Q620 44 580 44H130Q90 44 90 84V190"
            stroke={KF}
            strokeWidth="28"
            strokeDasharray="24 12"
          />
          <path
            d="M620 350V496Q620 536 580 536H130Q90 536 90 496V443"
            stroke={NB}
            strokeWidth="6"
            strokeDasharray="16 10"
          />
          <path d="M90 190H190L300 300H620" stroke={KF} strokeWidth="28" />
          <path d="M300 322H620" stroke={LB} strokeWidth="6" />
          <path d="M90 443H190L300 333H620" stroke={NB} strokeWidth="6" />
        </g>
        <circle className="tmap-stn" cx="90" cy="190" r="20" strokeWidth="7" />
        <circle className="tmap-stn" cx="90" cy="443" r="20" strokeWidth="7" />
        <rect
          x="280"
          y="266"
          width="40"
          height="88"
          rx="20"
          fill="#fff"
          stroke={MIRA}
          strokeWidth="8"
        />
        <rect className="tmap-stn" x="600" y="266" width="40" height="88" rx="20" strokeWidth="7" />
        <rect className="tmap-chip" x="145" y="24" width="420" height="40" rx="20" />
        <rect className="tmap-chip" x="145" y="516" width="420" height="40" rx="20" />
        <text className="t3" x="355" y="50" textAnchor="middle">
          Kettle &amp; Fern owes Larkspur 70 RUB
        </text>
        <text className="t3" x="355" y="542" textAnchor="middle">
          Ninefold Bakery owes Larkspur 15 RUB
        </text>
        <text className="t2" x="128" y="150">
          Kettle &amp; Fern
        </text>
        <text className="t2" x="128" y="494">
          Ninefold Bakery
        </text>
        <text className="t2" x="590" y="252" textAnchor="end">
          Larkspur Books
        </text>
        <text className="t2" x="300" y="400" textAnchor="middle" style={{ fill: MIRA }}>
          Mira
        </text>
        <text className="t3" x="590" y="396" textAnchor="end">
          100 LT = 100 RUB off
        </text>
        <text className="t3 on-line" x="342" y="307">
          70 LT
        </text>
        <path className="tmap-route" d="M90 190H190L300 300H566" fill="none" />
        <g className="tmap-token" transform="translate(566 300)">
          <circle r="18" fill={MIRA} stroke="#fff" strokeWidth="4" />
          <text className="t4 on-line" y="6" textAnchor="middle">
            LT
          </text>
        </g>
      </svg>

      <svg className="tmap-tall" viewBox="0 0 360 432" role="img" aria-labelledby={tallId}>
        <title id={tallId}>{DESCRIPTION}</title>
        <g fill="none" strokeLinejoin="round">
          <path
            d="M140 370H80Q40 370 40 330V116Q40 66 90 66"
            stroke={KF}
            strokeWidth="20"
            strokeDasharray="18 10"
          />
          <path
            d="M220 370H280Q320 370 320 330V116Q320 66 270 66"
            stroke={NB}
            strokeWidth="5"
            strokeDasharray="12 8"
          />
          <path d="M90 66V120L166 196V370" stroke={KF} strokeWidth="20" />
          <path d="M184 196V370" stroke={LB} strokeWidth="5" />
          <path d="M270 66V120L194 196V370" stroke={NB} strokeWidth="5" />
        </g>
        <circle className="tmap-stn" cx="90" cy="66" r="14" strokeWidth="5" />
        <circle className="tmap-stn" cx="270" cy="66" r="14" strokeWidth="5" />
        <rect
          x="140"
          y="178"
          width="80"
          height="36"
          rx="18"
          fill="#fff"
          stroke={MIRA}
          strokeWidth="6"
        />
        <rect className="tmap-stn" x="140" y="352" width="80" height="36" rx="18" strokeWidth="5" />
        <rect className="tmap-chip" x="4" y="234" width="72" height="32" rx="16" />
        <rect className="tmap-chip" x="284" y="234" width="72" height="32" rx="16" />
        <text className="t4" x="40" y="256" textAnchor="middle">
          70 RUB
        </text>
        <text className="t4" x="320" y="256" textAnchor="middle">
          15 RUB
        </text>
        <text className="t3" x="20" y="34">
          Kettle &amp; Fern
        </text>
        <text className="t3" x="340" y="34" textAnchor="end">
          Ninefold Bakery
        </text>
        <text className="t2" x="232" y="205" style={{ fill: MIRA }}>
          Mira
        </text>
        <text className="t3" x="180" y="420" textAnchor="middle">
          Larkspur Books
        </text>
        <text className="t4" x="206" y="304">
          100 LT spent
        </text>
        <text className="t4 on-line" x="166" y="270" textAnchor="middle">
          70
        </text>
        <path className="tmap-route" d="M90 66V120L166 196V334" fill="none" />
        <g className="tmap-token" transform="translate(166 334)">
          <circle r="14" fill={MIRA} stroke="#fff" strokeWidth="4" />
          <text className="t4 on-line" y="6" textAnchor="middle">
            LT
          </text>
        </g>
      </svg>
    </div>
  );
}
