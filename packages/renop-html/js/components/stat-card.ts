/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {createStatCard as createStatCardBase, StatCard} from '@renop/ui/stat-card';
import {createIcon} from './icon.js';

/**
 * Dashboard statistic card custom element with icon support.
 */
export class RenopStatCard extends StatCard {
}

if (!customElements.get('renop-stat-card')) {
    customElements.define('renop-stat-card', RenopStatCard);
}

export interface StatCardProps {
    icon?: string;
    label?: string;
    value?: string;
    subtext?: string;
    variant?: string;
    valueId?: string;
}

/**
 * Create a statistic card element with icon rendering.
 * @param props - Card configuration.
 */
export function createStatCard(props: StatCardProps = {}): HTMLElement {
    const iconNode = props.icon ? createIcon(props.icon) : null;
    return createStatCardBase({...props, icon: iconNode});
}
