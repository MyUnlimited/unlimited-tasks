<template>
	<!-- Unlimited: AGPL §13 verlangt den gut sichtbaren Weg zum geänderten Quellcode. -->
	<p class="menu-bottom-links">
		<BaseButton
			class="menu-bottom-link"
			:href="computedUrl"
			target="_blank"
		>
			{{ $t('misc.poweredBy') }}
		</BaseButton>
		<BaseButton
			class="menu-bottom-link"
			:href="SOURCE_CODE"
			target="_blank"
		>
			{{ $t('misc.sourceCode') }}
		</BaseButton>
	</p>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import BaseButton from '@/components/base/BaseButton.vue'
import {POWERED_BY as poweredByUrl, SOURCE_CODE} from '@/urls'

const props = defineProps<{
	utmMedium: string;
}>()

const computedUrl = computed(() => `${poweredByUrl}&utm_medium=${props.utmMedium}`)
</script>

<style lang="scss">
.menu-bottom-link {
	color: var(--grey-300);
	text-align: center;
	display: block;
	padding-block-start: 1rem;
	padding-block-end: 1rem;
	font-size: .8rem;
}
</style>
