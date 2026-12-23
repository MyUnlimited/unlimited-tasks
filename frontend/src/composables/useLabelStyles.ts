import type {Label} from '@/client/generated'

export function getLabelColor(label: Label): string {
	const color = label.hex_color ?? ''
	if (color === '' || color.startsWith('#') || color.startsWith('var(')) {
		return color
	}

	return `#${color}`
}

export function useLabelStyles() {
	function getLabelStyles(label: Label) {
		const color = getLabelColor(label)
		return {
			// Unlimited: getönte Fläche mit heller Schrift statt voller Farbe.
			'background': color ? `color-mix(in srgb, ${color} 22%, var(--scheme-main))` : 'var(--grey-200)',
			'color': color ? `color-mix(in srgb, ${color} 45%, #fff)` : 'var(--grey-800)',
		}
	}

	return {
		getLabelStyles,
	}
}
