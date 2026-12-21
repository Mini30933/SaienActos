import { Center } from "@hope-ui/solid"
import { Show } from "solid-js"
import { useT } from "~/hooks"
import { Q_MASCOT } from "~/utils/brand"

/**
 * 空存储状态：把原来的 "failed get storage: storage not found" 报错文字
 * 换成 Q 版液态玻璃小助手插画 + 引导按钮。
 */
export const StorageEmpty = (props: { onGoStorages?: () => void }) => {
  const t = useT()
  return (
    <Center w="$full" py="$3" class="q-empty">
      <div class="q-empty-card">
        <div class="q-mascot-wrap">
          <span class="q-mascot-halo" />
          <img
            class="q-mascot"
            src={Q_MASCOT}
            alt="OpenList 小助手"
            draggable={false}
          />
          <span class="q-mascot-shadow" />
        </div>
        <div class="q-empty-title">还没有添加存储哦～</div>
        <div class="q-empty-sub">
          把网盘或本地文件夹添加为存储
          <br />
          小助手马上帮你整理得井井有条
        </div>
        <Show when={props.onGoStorages}>
          <button
            type="button"
            class="q-glass-btn"
            onClick={() => props.onGoStorages?.()}
          >
            <svg
              class="q-glass-btn-icon"
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              stroke-width="2.4"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M12 5v14M5 12h14" />
            </svg>
            <span>{t("global.go_to_storages")}</span>
          </button>
        </Show>
      </div>
    </Center>
  )
}