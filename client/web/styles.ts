export const styles = `
.dsh-plugin-root{container-type:inline-size;color-scheme:light;display:flex;flex-direction:column;height:100%;min-height:0;min-width:0;position:relative;background:var(--dsh-bg);color:var(--dsh-fg);font-size:13.5px;line-height:1.5;-webkit-font-smoothing:antialiased;--dsh-bg:var(--background,#ffffff);--dsh-card:var(--card,#fafafa);--dsh-surface:var(--card,#ffffff);--dsh-surface-subtle:var(--accent,#f3f4f6);--dsh-hover:rgba(0,0,0,0.04);--dsh-active:rgba(0,0,0,0.075);--dsh-border:var(--border,rgba(0,0,0,0.075));--dsh-border-strong:rgba(0,0,0,0.13);--dsh-fg:var(--foreground,#141416);--dsh-fg-secondary:#52525b;--dsh-muted:var(--muted-foreground,#8a8a93);--dsh-primary:#141416;--dsh-primary-fg:#ffffff;--dsh-accent:#4d6bfe;--dsh-accent-bg:rgba(77,107,254,0.09);--dsh-accent-bd:rgba(77,107,254,0.24);--dsh-bar-track:rgba(0,0,0,0.08);--dsh-bar-fill:#4d6bfe;--dsh-spark:rgba(0,0,0,0.14);--dsh-spark-peak:#4d6bfe;--dsh-shadow-card:0 1px 2px rgba(0,0,0,0.03);--dsh-shadow-composer:0 6px 24px rgba(0,0,0,0.05);--dsh-shadow-pop:0 18px 48px rgba(0,0,0,0.14),0 0 0 1px rgba(0,0,0,0.07);--dsh-scroll-thumb:rgba(115,115,115,0.22);--dsh-scroll-thumb-active:rgba(115,115,115,0.38);--dsh-scroll-thumb-hover:rgba(115,115,115,0.58);--dsh-ok-dot:#22c55e;--dsh-ok-bg:rgba(22,163,74,0.1);--dsh-ok-fg:#15803d;--dsh-ok-bd:rgba(22,163,74,0.25);--dsh-busy-dot:#4d6bfe;--dsh-busy-bg:rgba(77,107,254,0.09);--dsh-busy-fg:#3b5bdb;--dsh-busy-bd:rgba(77,107,254,0.24);--dsh-warn-dot:#f59e0b;--dsh-warn-bg:rgba(217,119,6,0.07);--dsh-warn-fg:#b45309;--dsh-warn-bd:rgba(217,119,6,0.28);--dsh-err-bg:rgba(220,38,38,0.08);--dsh-err-fg:#dc2626;--dsh-err-bd:rgba(220,38,38,0.24)}
.dsh-plugin-root[data-theme="dark"],.dark .dsh-plugin-root{color-scheme:dark;--dsh-bg:var(--background,#0c0c0e);--dsh-card:#111114;--dsh-surface:#131316;--dsh-surface-subtle:#18181c;--dsh-hover:rgba(255,255,255,0.042);--dsh-active:rgba(255,255,255,0.08);--dsh-border:var(--border,rgba(255,255,255,0.07));--dsh-border-strong:rgba(255,255,255,0.13);--dsh-fg:var(--foreground,#f4f4f5);--dsh-fg-secondary:#a1a1aa;--dsh-muted:var(--muted-foreground,#71717a);--dsh-primary:#f4f4f5;--dsh-primary-fg:#0c0c0e;--dsh-accent:#6c87ff;--dsh-accent-bg:rgba(108,135,255,0.12);--dsh-accent-bd:rgba(108,135,255,0.28);--dsh-bar-track:rgba(255,255,255,0.09);--dsh-bar-fill:#6c87ff;--dsh-spark:rgba(255,255,255,0.16);--dsh-spark-peak:#6c87ff;--dsh-shadow-card:0 1px 2px rgba(0,0,0,0.25);--dsh-shadow-composer:0 10px 32px rgba(0,0,0,0.38);--dsh-shadow-pop:0 24px 64px rgba(0,0,0,0.68),0 0 0 1px rgba(255,255,255,0.09);--dsh-scroll-thumb:rgba(255,255,255,0.16);--dsh-scroll-thumb-active:rgba(255,255,255,0.28);--dsh-scroll-thumb-hover:rgba(255,255,255,0.46);--dsh-ok-dot:#4ade80;--dsh-ok-bg:rgba(74,222,128,0.12);--dsh-ok-fg:#4ade80;--dsh-ok-bd:rgba(74,222,128,0.25);--dsh-busy-dot:#6c87ff;--dsh-busy-bg:rgba(108,135,255,0.12);--dsh-busy-fg:#8ea4ff;--dsh-busy-bd:rgba(108,135,255,0.28);--dsh-warn-dot:#fbbf24;--dsh-warn-bg:rgba(251,191,36,0.075);--dsh-warn-fg:#fbbf24;--dsh-warn-bd:rgba(251,191,36,0.24);--dsh-err-bg:rgba(248,113,113,0.1);--dsh-err-fg:#f87171;--dsh-err-bd:rgba(248,113,113,0.26)}
.dsh-plugin-root *{box-sizing:border-box}
.dsh-plugin-root h2,.dsh-plugin-root h3,.dsh-plugin-root h4,.dsh-plugin-root p{margin:0}
.dsh-plugin-mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-variant-numeric:tabular-nums}
.dsh-plugin-muted{color:var(--dsh-muted)}
.dsh-plugin-dot{width:6px;height:6px;border-radius:999px;flex-shrink:0;display:inline-block}
.dsh-plugin-dot[data-tone="ok"]{background:var(--dsh-ok-dot)}
.dsh-plugin-dot[data-tone="warn"]{background:var(--dsh-warn-dot)}
.dsh-plugin-dot[data-tone="busy"]{background:var(--dsh-busy-dot)}
.dsh-plugin-dot[data-tone="error"]{background:var(--dsh-err-fg)}
.dsh-plugin-dot[data-tone="muted"]{background:var(--dsh-muted)}
.dsh-plugin-topbar{height:52px;flex-shrink:0;border-bottom:1px solid var(--dsh-border);padding:0 20px;display:flex;align-items:center;justify-content:space-between;gap:12px;background:var(--dsh-bg);position:relative;z-index:20}
.dsh-plugin-topbar-left{display:flex;align-items:center;gap:8px;min-width:0;flex:1}
.dsh-plugin-topbar-right{display:flex;align-items:center;gap:8px;flex-shrink:0}
.dsh-plugin-title{font-size:14px;font-weight:600;letter-spacing:-0.01em;color:var(--dsh-fg);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dsh-plugin-divider-v{width:1px;height:14px;background:var(--dsh-border-strong);flex-shrink:0}
.dsh-plugin-quiet-btn{appearance:none;border:0;background:transparent;color:var(--dsh-fg-secondary);display:inline-flex;align-items:center;gap:5px;height:28px;padding:0 8px;border-radius:7px;font-size:12.5px;cursor:pointer;min-width:0;transition:background-color 140ms ease,color 140ms ease}
.dsh-plugin-quiet-btn:hover,.dsh-plugin-quiet-btn[data-open="true"]{background:var(--dsh-hover);color:var(--dsh-fg)}
.dsh-plugin-quiet-btn:disabled{opacity:0.45;cursor:not-allowed}
.dsh-plugin-icon-btn{appearance:none;border:0;background:transparent;color:var(--dsh-fg-secondary);width:28px;height:28px;border-radius:7px;display:inline-flex;align-items:center;justify-content:center;cursor:pointer;flex-shrink:0;transition:background-color 140ms ease,color 140ms ease}
.dsh-plugin-icon-btn:hover,.dsh-plugin-icon-btn[data-open="true"]{background:var(--dsh-hover);color:var(--dsh-fg)}
.dsh-plugin-icon-btn:disabled{opacity:0.45;cursor:not-allowed}
.dsh-plugin-spin{animation:dsh-plugin-spin 900ms linear infinite}
@keyframes dsh-plugin-spin{from{transform:rotate(0deg)}to{transform:rotate(360deg)}}
.dsh-plugin-balance-pill{appearance:none;border:1px solid var(--dsh-border);background:var(--dsh-card);color:var(--dsh-fg-secondary);border-radius:999px;height:28px;padding:0 11px;font-size:12px;display:inline-flex;align-items:center;gap:7px;cursor:pointer;font-variant-numeric:tabular-nums;white-space:nowrap;transition:border-color 140ms ease,background-color 140ms ease,color 140ms ease}
.dsh-plugin-balance-pill:hover,.dsh-plugin-balance-pill[data-open="true"]{border-color:var(--dsh-border-strong);background:var(--dsh-surface-subtle);color:var(--dsh-fg)}
.dsh-plugin-balance-pill strong{font-weight:600;color:var(--dsh-fg)}
.dsh-plugin-sep{opacity:0.4}
.dsh-plugin-chip{display:inline-flex;align-items:center;gap:4px;border:1px solid var(--dsh-border);border-radius:999px;padding:1px 8px;font-size:11px;line-height:1.5;white-space:nowrap;background:var(--dsh-surface-subtle);color:var(--dsh-muted)}
.dsh-plugin-chip[data-tone="ok"]{background:var(--dsh-ok-bg);color:var(--dsh-ok-fg);border-color:var(--dsh-ok-bd)}
.dsh-plugin-chip[data-tone="busy"]{background:var(--dsh-busy-bg);color:var(--dsh-busy-fg);border-color:var(--dsh-busy-bd)}
.dsh-plugin-chip[data-tone="warn"]{background:var(--dsh-warn-bg);color:var(--dsh-warn-fg);border-color:var(--dsh-warn-bd)}
.dsh-plugin-chip[data-tone="error"]{background:var(--dsh-err-bg);color:var(--dsh-err-fg);border-color:var(--dsh-err-bd)}
.dsh-plugin-chip[data-tone="accent"]{background:var(--dsh-accent-bg);color:var(--dsh-accent);border-color:var(--dsh-accent-bd)}
.dsh-plugin-banner{padding:8px 20px;border-bottom:1px solid var(--dsh-border);font-size:12px;display:flex;align-items:center;justify-content:center;gap:8px;flex-shrink:0}
.dsh-plugin-banner[data-tone="error"]{background:var(--dsh-err-bg);color:var(--dsh-err-fg)}
.dsh-plugin-banner[data-tone="warn"]{background:var(--dsh-warn-bg);color:var(--dsh-warn-fg)}
.dsh-plugin-hub{flex:1;min-height:0;overflow-y:auto;overflow-x:hidden;overscroll-behavior:contain;padding:24px 20px 48px}
.dsh-plugin-hub-inner{max-width:760px;margin:0 auto;display:flex;flex-direction:column;gap:20px}
.dsh-plugin-status-strip{background:var(--dsh-card);border:1px solid var(--dsh-border);border-radius:14px;padding:15px 18px;box-shadow:var(--dsh-shadow-card);display:flex;flex-direction:column;gap:12px}
.dsh-plugin-status-top{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}
.dsh-plugin-plan-id{display:flex;align-items:center;gap:8px;min-width:0;flex-wrap:wrap}
.dsh-plugin-plan-badge{display:inline-flex;align-items:center;gap:6px;font-size:13px;font-weight:600;color:var(--dsh-fg)}
.dsh-plugin-plan-meta{font-size:12px;color:var(--dsh-muted);overflow:hidden;text-overflow:ellipsis}
.dsh-plugin-wallets-row{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;font-size:12.5px}
.dsh-plugin-wallets-list{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.dsh-plugin-wallet-badge{display:inline-flex;align-items:center;gap:5px;padding:3px 9px;border-radius:8px;border:1px solid var(--dsh-border);background:var(--dsh-bg);font-size:12px;font-variant-numeric:tabular-nums;color:var(--dsh-fg)}
.dsh-plugin-wallet-badge strong{font-weight:600}
.dsh-plugin-status-extra{padding-top:12px;border-top:1px solid var(--dsh-border);display:flex;flex-direction:column;gap:12px}
.dsh-plugin-extra-row{display:flex;align-items:flex-end;justify-content:space-between;gap:20px;flex-wrap:wrap}
.dsh-plugin-extra-stats{display:flex;flex-direction:column;gap:3px}
.dsh-plugin-extra-title{font-size:12px;font-weight:500;color:var(--dsh-fg-secondary)}
.dsh-plugin-extra-nums{font-size:12px;color:var(--dsh-muted);font-variant-numeric:tabular-nums}
.dsh-plugin-extra-nums strong{color:var(--dsh-fg);font-weight:600}
.dsh-plugin-breakdown-grid{display:flex;flex-wrap:wrap;gap:6px}
.dsh-plugin-bars{display:flex;align-items:flex-end;gap:4px;height:30px}
.dsh-plugin-bars[data-compact="true"]{width:216px;flex-shrink:0}
.dsh-plugin-bar-col{flex:1;min-width:4px;min-height:3px;border-radius:2.5px;background:var(--dsh-spark)}
.dsh-plugin-bar-col[data-peak="true"]{background:var(--dsh-spark-peak)}
.dsh-plugin-env-foot{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:11.5px;color:var(--dsh-muted);flex-wrap:wrap}
.dsh-plugin-link-row{display:flex;align-items:center;gap:10px;flex-wrap:wrap;font-size:12px}
.dsh-plugin-link-row a{color:var(--dsh-accent);text-decoration:none}
.dsh-plugin-link-row a:hover{text-decoration:underline}
.dsh-plugin-inline-alert{padding:8px 11px;border-radius:9px;font-size:12px;border:1px solid var(--dsh-err-bd);background:var(--dsh-err-bg);color:var(--dsh-err-fg)}
.dsh-plugin-composer-box{background:var(--dsh-surface);border:1px solid var(--dsh-border-strong);border-radius:16px;padding:12px 14px 10px;box-shadow:var(--dsh-shadow-composer);position:relative;display:flex;flex-direction:column;gap:8px;transition:border-color 140ms ease}
.dsh-plugin-composer-box:focus-within{border-color:var(--dsh-muted)}
.dsh-plugin-composer-textarea{width:100%;border:0;outline:none;background:transparent;resize:none;font:inherit;font-size:13.5px;line-height:1.55;min-height:44px;max-height:160px;color:var(--dsh-fg);overscroll-behavior:contain;padding:0}
.dsh-plugin-composer-textarea::placeholder{color:var(--dsh-muted)}
.dsh-plugin-composer-textarea:disabled{opacity:0.55;cursor:not-allowed}
.dsh-plugin-composer-bar{display:flex;align-items:center;justify-content:space-between;gap:8px}
.dsh-plugin-composer-meta{display:flex;align-items:center;gap:4px;min-width:0;flex-wrap:wrap}
.dsh-plugin-meta-chip{appearance:none;border:0;background:transparent;color:var(--dsh-muted);display:inline-flex;align-items:center;gap:5px;height:26px;padding:0 8px;border-radius:7px;font-size:12px;cursor:pointer;white-space:nowrap;max-width:280px;transition:background-color 140ms ease,color 140ms ease}
.dsh-plugin-meta-chip:hover,.dsh-plugin-meta-chip[data-open="true"]{background:var(--dsh-hover);color:var(--dsh-fg-secondary)}
.dsh-plugin-meta-chip:disabled{opacity:0.45;cursor:not-allowed}
.dsh-plugin-meta-chip span{overflow:hidden;text-overflow:ellipsis}
.dsh-plugin-send-group{display:flex;align-items:center;gap:8px;flex-shrink:0}
.dsh-plugin-send-btn{appearance:none;border:0;width:30px;height:30px;border-radius:999px;background:var(--dsh-primary);color:var(--dsh-primary-fg);display:inline-flex;align-items:center;justify-content:center;cursor:pointer;flex-shrink:0;transition:opacity 140ms ease,transform 120ms ease}
.dsh-plugin-send-btn:hover:not(:disabled){opacity:0.88}
.dsh-plugin-send-btn:active:not(:disabled){transform:scale(0.95)}
.dsh-plugin-send-btn:disabled{opacity:0.35;cursor:not-allowed}
.dsh-plugin-steer-btn{appearance:none;border:0;height:30px;padding:0 12px;border-radius:999px;background:var(--dsh-primary);color:var(--dsh-primary-fg);font-size:12px;font-weight:500;display:inline-flex;align-items:center;gap:5px;cursor:pointer}
.dsh-plugin-steer-btn:disabled{opacity:0.35;cursor:not-allowed}
.dsh-plugin-list-section{display:flex;flex-direction:column;gap:6px}
.dsh-plugin-list-toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:0 2px 4px;flex-wrap:wrap}
.dsh-plugin-seg-tabs{display:inline-flex;align-items:center;gap:16px}
.dsh-plugin-seg-tab{appearance:none;border:0;background:transparent;font-size:13px;color:var(--dsh-muted);padding:2px 0;cursor:pointer;transition:color 140ms ease}
.dsh-plugin-seg-tab:hover{color:var(--dsh-fg-secondary)}
.dsh-plugin-seg-tab[aria-pressed="true"]{color:var(--dsh-fg);font-weight:600}
.dsh-plugin-list-filters{display:flex;align-items:center;gap:8px}
.dsh-plugin-search-wrap{display:inline-flex;align-items:center;gap:6px;height:28px;padding:0 9px;border-radius:8px;border:1px solid var(--dsh-border);background:var(--dsh-card);color:var(--dsh-muted)}
.dsh-plugin-search-wrap:focus-within{border-color:var(--dsh-border-strong);color:var(--dsh-fg-secondary)}
.dsh-plugin-search-input{border:0;outline:none;background:transparent;width:150px;font:inherit;font-size:12px;color:var(--dsh-fg)}
.dsh-plugin-search-input::placeholder{color:var(--dsh-muted)}
.dsh-plugin-rows{display:flex;flex-direction:column;border-top:1px solid var(--dsh-border)}
.dsh-plugin-row{display:flex;align-items:flex-start;justify-content:space-between;gap:16px;padding:12px 12px;border-bottom:1px solid var(--dsh-border);position:relative;transition:background-color 120ms ease}
.dsh-plugin-row:hover{background:var(--dsh-hover)}
.dsh-plugin-row-btn{appearance:none;border:0;background:transparent;color:inherit;text-align:left;padding:0;cursor:pointer;display:flex;align-items:flex-start;justify-content:space-between;gap:16px;width:100%;min-width:0}
.dsh-plugin-row-body{min-width:0;flex:1;display:flex;flex-direction:column;gap:3px}
.dsh-plugin-row-title-line{display:flex;align-items:center;gap:7px;min-width:0}
.dsh-plugin-row-title{font-size:13.5px;font-weight:500;color:var(--dsh-fg);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dsh-plugin-row-snippet{font-size:12.5px;color:var(--dsh-muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dsh-plugin-row-right{display:flex;align-items:center;gap:12px;flex-shrink:0;padding-top:1px;position:relative}
.dsh-plugin-row-folder{font-size:12px;color:var(--dsh-muted);max-width:136px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.dsh-plugin-row-time{font-size:12px;color:var(--dsh-muted);font-variant-numeric:tabular-nums;min-width:52px;text-align:right;transition:opacity 120ms ease}
.dsh-plugin-row:hover .dsh-plugin-row-time,.dsh-plugin-row[data-menu-open="true"] .dsh-plugin-row-time{opacity:0}
.dsh-plugin-row-more{appearance:none;border:0;background:transparent;position:absolute;right:12px;top:12px;width:24px;height:24px;border-radius:6px;display:inline-flex;align-items:center;justify-content:center;color:var(--dsh-muted);cursor:pointer;opacity:0;pointer-events:none;transition:opacity 120ms ease,background-color 120ms ease,color 120ms ease}
.dsh-plugin-row:hover .dsh-plugin-row-more,.dsh-plugin-row:focus-within .dsh-plugin-row-more,.dsh-plugin-row[data-menu-open="true"] .dsh-plugin-row-more{opacity:1;pointer-events:auto}
.dsh-plugin-row-more:hover{background:var(--dsh-active);color:var(--dsh-fg)}
.dsh-plugin-rename-row{display:flex;gap:6px;align-items:center;width:100%}
.dsh-plugin-pin-badge{display:inline-flex;align-items:center;gap:3px;font-size:11px;font-weight:500;padding:1px 6px;border-radius:999px;background:var(--dsh-accent-bg);color:var(--dsh-accent);border:1px solid var(--dsh-accent-bd);flex-shrink:0}
.dsh-plugin-status-pill{display:inline-flex;align-items:center;gap:5px;font-size:11px;font-weight:500;padding:1px 7px;border-radius:999px;flex-shrink:0}
.dsh-plugin-status-pill[data-tone="warn"]{color:var(--dsh-warn-fg);background:var(--dsh-warn-bg);border:1px solid var(--dsh-warn-bd)}
.dsh-plugin-status-pill[data-tone="busy"]{color:var(--dsh-busy-fg);background:var(--dsh-busy-bg)}
.dsh-plugin-status-pill[data-tone="error"]{color:var(--dsh-err-fg);background:var(--dsh-err-bg)}
.dsh-plugin-thread-view{flex:1;min-height:0;display:flex;flex-direction:column;position:relative;background:var(--dsh-bg)}
.dsh-plugin-timeline{flex:1;min-height:0;overflow-y:auto;overflow-x:hidden;overscroll-behavior:contain;padding:20px 20px 28px}
.dsh-plugin-reading-col{max-width:720px;margin:0 auto;display:flex;flex-direction:column;gap:18px}
.dsh-plugin-load-more{appearance:none;border:0;background:transparent;align-self:center;font-size:12px;color:var(--dsh-muted);padding:5px 12px;border-radius:999px;cursor:pointer;display:inline-flex;align-items:center;gap:6px}
.dsh-plugin-load-more:hover:not(:disabled){background:var(--dsh-hover);color:var(--dsh-fg-secondary)}
.dsh-plugin-turn{display:flex;flex-direction:column;gap:10px}
.dsh-plugin-turn-meta{display:flex;align-items:center;gap:8px;flex-wrap:wrap;font-size:11.5px;color:var(--dsh-muted)}
.dsh-plugin-bubble-user{align-self:flex-end;max-width:82%;background:var(--dsh-surface-subtle);border:1px solid var(--dsh-border);border-radius:16px 16px 4px 16px;padding:10px 14px;font-size:13.5px;line-height:1.62;color:var(--dsh-fg);white-space:pre-wrap;overflow-wrap:anywhere}
.dsh-plugin-prose{font-size:14px;line-height:1.72;color:var(--dsh-fg);overflow-wrap:anywhere;min-width:0}
.dsh-plugin-trace{display:flex;flex-direction:column}
.dsh-plugin-trace-trigger{appearance:none;border:0;background:transparent;display:flex;align-items:center;gap:8px;padding:4px 8px;margin:0 -8px;border-radius:7px;font-size:12.5px;color:var(--dsh-muted);text-align:left;cursor:pointer;width:calc(100% + 16px);transition:background-color 120ms ease,color 120ms ease}
.dsh-plugin-trace-trigger:hover{background:var(--dsh-hover);color:var(--dsh-fg-secondary)}
.dsh-plugin-trace-chev{width:12px;font-size:10px;text-align:center;flex-shrink:0;transition:transform 140ms ease;display:inline-block}
.dsh-plugin-trace-trigger[aria-expanded="true"] .dsh-plugin-trace-chev{transform:rotate(90deg)}
.dsh-plugin-trace-kind{flex-shrink:0}
.dsh-plugin-trace-summary{white-space:nowrap;overflow:hidden;text-overflow:ellipsis;min-width:0;flex:1}
.dsh-plugin-trace-exit{font-size:11.5px;flex-shrink:0}
.dsh-plugin-trace-exit[data-tone="ok"]{color:var(--dsh-ok-fg)}
.dsh-plugin-trace-exit[data-tone="error"]{color:var(--dsh-err-fg)}
.dsh-plugin-trace-exit[data-tone="busy"]{color:var(--dsh-busy-fg)}
.dsh-plugin-trace-body{margin:4px 0 6px 20px;display:flex;flex-direction:column;gap:6px}
.dsh-plugin-codeblock{margin:0;padding:9px 12px;border-radius:10px;background:var(--dsh-card);border:1px solid var(--dsh-border);overflow:auto;overscroll-behavior:contain;max-height:260px;font-size:11.5px;line-height:1.55;color:var(--dsh-fg-secondary);white-space:pre-wrap;overflow-wrap:anywhere}
.dsh-plugin-error-card{border:1px solid var(--dsh-err-bd);border-radius:10px;padding:10px 12px;background:var(--dsh-err-bg);color:var(--dsh-err-fg);font-size:12.5px;white-space:pre-wrap;overflow-wrap:anywhere}
.dsh-plugin-approval{border:1px solid var(--dsh-warn-bd);border-radius:12px;padding:14px 16px;background:var(--dsh-warn-bg);display:flex;flex-direction:column;gap:10px}
.dsh-plugin-approval-head{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:13px;font-weight:600}
.dsh-plugin-approval-title{display:inline-flex;align-items:center;gap:8px;color:var(--dsh-fg)}
.dsh-plugin-approval-tag{font-size:11.5px;font-weight:500;color:var(--dsh-warn-fg)}
.dsh-plugin-approval-actions{display:flex;flex-wrap:wrap;gap:8px;align-items:center}
.dsh-plugin-question{display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:8px;background:var(--dsh-card);border:1px solid var(--dsh-border)}
.dsh-plugin-option-row{display:flex;flex-wrap:wrap;gap:6px}
.dsh-plugin-thread-composer-wrap{flex-shrink:0;padding:8px 20px 18px;background:var(--dsh-bg)}
.dsh-plugin-thread-composer-inner{max-width:720px;margin:0 auto}
.dsh-plugin-popover{position:absolute;background:var(--dsh-surface);border-radius:14px;box-shadow:var(--dsh-shadow-pop);z-index:60;overscroll-behavior:contain}
.dsh-plugin-balance-popover{top:48px;right:16px;width:324px;max-height:min(76vh,540px);overflow-y:auto;padding:16px;display:flex;flex-direction:column;gap:13px}
.dsh-plugin-bpop-head{display:flex;align-items:flex-start;justify-content:space-between;gap:10px;padding-bottom:12px;border-bottom:1px solid var(--dsh-border)}
.dsh-plugin-bpop-name{font-size:13px;font-weight:600;color:var(--dsh-fg);word-break:break-word}
.dsh-plugin-bpop-sub{font-size:11.5px;color:var(--dsh-muted);margin-top:2px}
.dsh-plugin-bpop-section{padding-bottom:12px;border-bottom:1px solid var(--dsh-border);display:flex;flex-direction:column;gap:8px}
.dsh-plugin-menu-popover{width:176px;padding:5px;border-radius:10px;display:flex;flex-direction:column;gap:1px}
.dsh-plugin-menu-item{appearance:none;border:0;background:transparent;display:flex;align-items:center;justify-content:space-between;gap:8px;width:100%;min-height:30px;padding:5px 9px;border-radius:6px;font-size:12.5px;color:var(--dsh-fg-secondary);text-align:left;cursor:pointer}
.dsh-plugin-menu-item:hover:not(:disabled){background:var(--dsh-hover);color:var(--dsh-fg)}
.dsh-plugin-menu-item:disabled{opacity:0.45;cursor:not-allowed}
.dsh-plugin-switcher-popover{top:48px;left:16px;width:min(320px,calc(100% - 32px));max-height:340px;overflow-y:auto;padding:8px;display:flex;flex-direction:column;gap:2px}
.dsh-plugin-switcher-label{font-size:11px;color:var(--dsh-muted);padding:4px 8px 6px}
.dsh-plugin-switcher-item{appearance:none;border:0;background:transparent;display:flex;flex-direction:column;gap:2px;width:100%;padding:8px 9px;border-radius:8px;text-align:left;cursor:pointer;color:var(--dsh-fg)}
.dsh-plugin-switcher-item:hover{background:var(--dsh-hover)}
.dsh-plugin-switcher-item[data-active="true"]{background:var(--dsh-active)}
.dsh-plugin-switcher-title{font-size:12.5px;font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dsh-plugin-switcher-sub{font-size:11.5px;color:var(--dsh-muted)}
.dsh-plugin-options-popover{bottom:calc(100% + 8px);left:10px;width:min(308px,calc(100% - 20px));max-height:360px;overflow-y:auto;padding:12px;display:flex;flex-direction:column;gap:10px}
.dsh-plugin-composer-box[data-mode="hub"] .dsh-plugin-options-popover{top:calc(100% + 8px);bottom:auto}
.dsh-plugin-composer-box[data-mode="thread"] .dsh-plugin-options-popover{bottom:calc(100% + 8px);top:auto}
.dsh-plugin-opt-group{display:flex;flex-direction:column;gap:5px}
.dsh-plugin-opt-label{font-size:11px;color:var(--dsh-muted)}
.dsh-plugin-opt-pills{display:flex;flex-wrap:wrap;gap:5px}
.dsh-plugin-opt-pill{appearance:none;font-size:11.5px;padding:4px 8px;border-radius:6px;border:1px solid var(--dsh-border);background:transparent;color:var(--dsh-fg-secondary);cursor:pointer;transition:background-color 120ms ease,color 120ms ease,border-color 120ms ease}
.dsh-plugin-opt-pill:hover{background:var(--dsh-hover);color:var(--dsh-fg)}
.dsh-plugin-opt-pill[data-selected="true"]{background:var(--dsh-primary);color:var(--dsh-primary-fg);border-color:var(--dsh-primary)}
.dsh-plugin-auth-box{border:1px solid var(--dsh-busy-bd);background:var(--dsh-busy-bg);border-radius:10px;padding:10px 12px;display:flex;flex-direction:column;gap:8px;font-size:12px}
.dsh-plugin-auth-box a{color:var(--dsh-accent);font-weight:500;text-decoration:none}
.dsh-plugin-auth-box a:hover{text-decoration:underline}
.dsh-plugin-empty-state{padding:36px 16px;text-align:center;color:var(--dsh-muted);font-size:13px}
.dsh-plugin-root textarea{overscroll-behavior:contain}
.dsh-plugin-root::-webkit-scrollbar,.dsh-plugin-root ::-webkit-scrollbar{width:8px;height:8px}
.dsh-plugin-root::-webkit-scrollbar-track,.dsh-plugin-root ::-webkit-scrollbar-track,.dsh-plugin-root::-webkit-scrollbar-corner,.dsh-plugin-root ::-webkit-scrollbar-corner{background:transparent}
.dsh-plugin-root::-webkit-scrollbar-button,.dsh-plugin-root ::-webkit-scrollbar-button{display:none;width:0;height:0}
.dsh-plugin-root::-webkit-scrollbar-thumb,.dsh-plugin-root ::-webkit-scrollbar-thumb{background-color:var(--dsh-scroll-thumb);border:2px solid transparent;background-clip:content-box;border-radius:999px;min-height:28px;min-width:28px}
.dsh-plugin-hub:hover::-webkit-scrollbar-thumb,.dsh-plugin-timeline:hover::-webkit-scrollbar-thumb,.dsh-plugin-popover:hover::-webkit-scrollbar-thumb,.dsh-plugin-codeblock:hover::-webkit-scrollbar-thumb,.dsh-plugin-root textarea:hover::-webkit-scrollbar-thumb{background-color:var(--dsh-scroll-thumb-active)}
.dsh-plugin-root::-webkit-scrollbar-thumb:hover,.dsh-plugin-root ::-webkit-scrollbar-thumb:hover{background-color:var(--dsh-scroll-thumb-hover)}
@supports not selector(::-webkit-scrollbar){
  .dsh-plugin-hub,.dsh-plugin-timeline,.dsh-plugin-popover,.dsh-plugin-codeblock,.dsh-plugin-root textarea{scrollbar-width:thin;scrollbar-color:var(--dsh-scroll-thumb-active) transparent}
}
.dsh-plugin-section{border:1px solid var(--dsh-border);border-radius:8px;padding:10px;display:grid;gap:8px;background:var(--background,transparent)}
.dsh-plugin-section-head{display:flex;align-items:center;justify-content:space-between;gap:6px;font-size:12px;font-weight:600}
.dsh-plugin-settings{height:auto;padding:16px;gap:12px;background:transparent}
.dsh-plugin-settings-head{display:flex;flex-wrap:wrap;align-items:flex-start;justify-content:space-between;gap:10px}
.dsh-plugin-settings-title{display:grid;gap:4px;min-width:0;flex:1}
.dsh-plugin-settings-title h3{font-size:14px;font-weight:600}
.dsh-plugin-settings-chips{display:flex;flex-wrap:wrap;align-items:center;gap:6px}
.dsh-plugin-settings-homes{display:grid;gap:8px}
.dsh-plugin-settings-home{border:1px solid var(--dsh-border);border-radius:8px;padding:8px 10px;display:grid;gap:4px;background:var(--dsh-surface)}
.dsh-plugin-settings-home-row{display:flex;flex-wrap:wrap;align-items:center;gap:6px}
.dsh-plugin-settings-home-meta{display:flex;flex-wrap:wrap;align-items:center;gap:8px;font-size:12px}
.dsh-plugin-thread-meta{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:12px;color:var(--dsh-muted)}
.dsh-plugin-trace-group{display:flex;flex-direction:column}
.dsh-plugin-trace-group-list{margin:4px 0 4px 12px;padding-left:10px;border-left:1px solid var(--dsh-border-strong);display:flex;flex-direction:column;gap:2px}
.dsh-plugin-trace-md{padding:6px 10px;border-left:2px solid var(--dsh-border-strong);color:var(--dsh-fg-secondary);font-size:12.5px;line-height:1.6}
.dsh-plugin-md{display:flex;flex-direction:column;gap:8px;min-width:0}
.dsh-plugin-md-p{margin:0;white-space:pre-wrap;overflow-wrap:anywhere}
.dsh-plugin-md-h{font-weight:600;line-height:1.35;color:var(--dsh-fg);margin-top:4px}
.dsh-plugin-md-h1{font-size:18px}
.dsh-plugin-md-h2{font-size:16px}
.dsh-plugin-md-h3{font-size:14.5px}
.dsh-plugin-md-h4,.dsh-plugin-md-h5,.dsh-plugin-md-h6{font-size:13.5px}
.dsh-plugin-md-list{margin:0;padding-left:20px;display:flex;flex-direction:column;gap:4px}
.dsh-plugin-md-list-ul{list-style:disc}
.dsh-plugin-md-list-ol{list-style:decimal}
.dsh-plugin-md-strong{font-weight:600}
.dsh-plugin-md-em{font-style:italic}
.dsh-plugin-md-strike{text-decoration:line-through;opacity:0.75}
.dsh-plugin-md-li{overflow-wrap:anywhere}
.dsh-plugin-md-quote{margin:0;padding:4px 12px;border-left:3px solid var(--dsh-border-strong);color:var(--dsh-fg-secondary);background:var(--dsh-card);border-radius:0 6px 6px 0}
.dsh-plugin-md-hr{border:0;border-top:1px solid var(--dsh-border-strong);margin:4px 0}
.dsh-plugin-md-code-block{border:1px solid var(--dsh-border);border-radius:10px;background:var(--dsh-card);overflow:hidden}
.dsh-plugin-md-code-lang{padding:4px 12px;font-size:11px;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;color:var(--dsh-muted);border-bottom:1px solid var(--dsh-border);background:var(--dsh-surface-subtle)}
.dsh-plugin-md-pre{margin:0;padding:10px 12px;overflow-x:auto;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:12px;line-height:1.55;color:var(--dsh-fg)}
.dsh-plugin-md-code-inline{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:0.9em;padding:1px 5px;border-radius:5px;background:var(--dsh-surface-subtle);border:1px solid var(--dsh-border);color:var(--dsh-fg)}
.dsh-plugin-md-link{color:var(--dsh-accent);text-decoration:none}
.dsh-plugin-md-link:hover{text-decoration:underline}
.dsh-plugin-md-table-wrap{overflow-x:auto;border:1px solid var(--dsh-border);border-radius:8px}
.dsh-plugin-md-table{width:100%;border-collapse:collapse;font-size:12.5px}
.dsh-plugin-md-table th,.dsh-plugin-md-table td{padding:6px 10px;border-bottom:1px solid var(--dsh-border);text-align:left;vertical-align:top}
.dsh-plugin-md-table th{background:var(--dsh-surface-subtle);font-weight:600;color:var(--dsh-fg)}
.dsh-plugin-md-table tr:last-child td{border-bottom:0}
@container(max-width:560px){
  .dsh-plugin-topbar{padding:0 12px}
  .dsh-plugin-hub{padding:16px 12px 36px}
  .dsh-plugin-timeline{padding:14px 12px 22px}
  .dsh-plugin-thread-composer-wrap{padding:6px 12px 14px}
  .dsh-plugin-row-folder{display:none}
  .dsh-plugin-search-input{width:112px}
  .dsh-plugin-bars[data-compact="true"]{width:100%}
}
@media(hover:none){.dsh-plugin-row-right{padding-right:28px}.dsh-plugin-row-more{opacity:0.75;pointer-events:auto}.dsh-plugin-row:hover .dsh-plugin-row-time{opacity:1}}
@media(prefers-reduced-motion:reduce){.dsh-plugin-trace-chev,.dsh-plugin-spin{transition:none;animation:none}}
`;
