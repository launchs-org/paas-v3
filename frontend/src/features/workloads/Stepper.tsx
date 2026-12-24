"use client"

// 追加の流れの上の「いま何番目か」の表示(見本の .stepper)

/** 流れの 1 段 */
export interface StepItem {
  title: string
  answer?: string
  /** 押せる段なら、押したときの動き */
  go?: () => void
}

/** 番号つきの流れを出す。current は 1 から数える */
export function Stepper({ title, steps, current }: { title: string; steps: StepItem[]; current: number }) {
  return (
    <>
      <h1>{title}</h1>
      <ol className="stepper" style={{ gridTemplateColumns: "repeat(" + steps.length + ",minmax(0,1fr))" }} aria-label="公開までの流れ">
        {steps.map((step, index) => {
          const position = index + 1
          return (
            <li key={step.title} className={position <= current ? "reached" : "ahead"}>
              <button aria-current={position === current ? "step" : undefined} disabled={!step.go} onClick={step.go}>
                <span className="num">{position < current ? "✓" : position}</span>
                <span>
                  <span>{step.title}</span>
                  <br />
                  <span className="sub">{position < current ? (step.answer ?? "") : ""}</span>
                </span>
              </button>
            </li>
          )
        })}
      </ol>
    </>
  )
}

/** テンプレートで追加するときの流れ */
export const TEMPLATE_STEPS = ["選ぶ", "確かめる", "準備中", "追加完了"]
