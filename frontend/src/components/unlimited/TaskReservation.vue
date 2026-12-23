<template>
	<section
		class="reservation"
		:class="{'is-reserved': reservation, 'is-locked': reservation?.locked}"
		:aria-label="$t('reservation.title')"
	>
		<Icon
			:icon="reservation ? 'lock' : 'lock-open'"
			class="reservation__icon"
		/>
		<div
			class="reservation__text"
			aria-live="polite"
		>
			<strong>{{ headline }}</strong>
			<span
				v-if="reservation"
				v-tooltip="formatDateLong(reservation.since)"
			>
				{{ detail }}
			</span>
		</div>
		<XButton
			v-if="canChange"
			variant="secondary"
			class="reservation__button"
			:loading="mutation.isPending.value"
			@click="mutation.mutate({taskId: task.id!, reserved: !reservation})"
		>
			{{ reservation ? $t('reservation.release') : $t('reservation.reserve') }}
		</XButton>
	</section>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import type {Task} from '@/client/generated'
import {useSetTaskReservationMutation} from '@/client/queries/reservations'
import {formatDateLong, formatDateSince} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'

const props = defineProps<{
	task: Task,
	canWrite: boolean,
	isAdmin: boolean,
}>()

const {t} = useI18n({useScope: 'global'})
const mutation = useSetTaskReservationMutation()

const reservation = computed(() => props.task.reservation)
const canChange = computed(() => props.canWrite && (!reservation.value?.locked || props.isAdmin))
const headline = computed(() => {
	if (!reservation.value) return t('reservation.free')
	return t('reservation.by', {user: getDisplayName(reservation.value.user)})
})
// Reservations made in the browser have no branch to show.
const detail = computed(() => {
	if (!reservation.value) return ''
	const since = formatDateSince(reservation.value.since)
	return reservation.value.holder === 'web' ? since : `${reservation.value.holder} · ${since}`
})
</script>

<style lang="scss" scoped>
.reservation {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .5rem .75rem;
	margin-block-end: 1rem;
	padding: .75rem;
	background: var(--grey-50);
	border: 1px solid var(--grey-200);
	border-radius: 10px;

	&.is-reserved {
		border-color: color-mix(in srgb, var(--primary) 50%, transparent);
	}

	&.is-locked {
		border-color: color-mix(in srgb, var(--warning) 50%, transparent);
	}
}

.reservation__icon {
	color: var(--grey-500);

	.is-reserved & {
		color: var(--primary);
	}

	.is-locked & {
		color: var(--warning);
	}
}

.reservation__text {
	flex: 1 1 8rem;
	min-inline-size: 0;
	font-size: .75rem;
	color: var(--grey-500);
	overflow-wrap: anywhere;

	strong {
		display: block;
		font-size: .875rem;
		font-weight: 600;
		color: var(--grey-900);
	}
}
</style>
