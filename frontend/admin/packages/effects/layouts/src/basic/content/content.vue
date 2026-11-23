<script lang="ts" setup>
import type {
  RouteLocationNormalizedLoadedGeneric,
} from 'vue-router';

import { type VNode } from 'vue';
import { RouterView } from 'vue-router';

import { usePreferences } from '@vben/preferences';
import { storeToRefs, useTabbarStore } from '@vben/stores';

import { IFrameRouterView } from '../../iframe';

defineOptions({ name: 'LayoutContent' });

const tabbarStore = useTabbarStore();
const { keepAlive } = usePreferences();

const { getCachedTabs, getExcludeCachedTabs, renderRouteView } =
  storeToRefs(tabbarStore);

/**
 * Transform components, automatically adding a name
 * @param component
 */
function transformComponent(
  component: VNode,
  route: RouteLocationNormalizedLoadedGeneric,
) {
  // Component view not found: if a fallback view is configured, return it; otherwise throw an error
  if (!component) {
    console.error(
      'Component view not found，please check the route configuration',
    );
    return undefined;
  }

  const routeName = route.name as string;
  // If the component has no name, return it directly
  if (!routeName) {
    return component;
  }
  const componentName = (component?.type as any)?.name;

  // If a name has already been set, return it directly
  if (componentName) {
    return component;
  }

  // If componentName matches routeName, return it directly
  if (componentName === routeName) {
    return component;
  }

  // Set the name
  component.type ||= {};
  (component.type as any).name = routeName;

  return component;
}
</script>

<template>
  <div class="relative h-full">
    <IFrameRouterView />
    <!--
      NOTE: Do not add <Transition mode="out-in"> back here — out-in waits for the leaving
      child component to fire transitionend, while a KeepAlive leaving component does not fire
      leave after being deactivated, so the entering component can never mount (the page goes blank).
    -->
    <RouterView v-slot="{ Component, route }">
      <Transition>
        <KeepAlive
          v-if="keepAlive"
          :exclude="getExcludeCachedTabs"
          :include="getCachedTabs"
        >
          <component
            :is="transformComponent(Component, route)"
            v-if="renderRouteView"
            v-show="!route.meta.iframeSrc"
            :key="route.fullPath"
          />
        </KeepAlive>
        <component
          :is="Component"
          v-else-if="renderRouteView"
          :key="route.fullPath"
        />
      </Transition>
    </RouterView>
  </div>
</template>
