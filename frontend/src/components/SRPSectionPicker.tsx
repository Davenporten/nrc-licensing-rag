import { useState } from 'react'
import { cn } from '@/lib/utils'

interface Section {
  id: string
  label: string
}

interface Group {
  title: string
  sections: Section[]
}

const GROUPS: Group[] = [
  {
    title: 'NUREG-0800 — Ch. 2: Site Characteristics',
    sections: [
      { id: '2.1', label: '2.1 — Site Location & Description' },
      { id: '2.2', label: '2.2 — Nearby Industrial, Transportation, and Military Facilities' },
      { id: '2.3', label: '2.3 — Meteorology' },
      { id: '2.4', label: '2.4 — Hydrologic Engineering' },
      { id: '2.5', label: '2.5 — Geology, Seismology, and Geotechnical Engineering' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 3: Design of Structures & Components',
    sections: [
      { id: '3.0', label: '3.0 — General' },
      { id: '3.2', label: '3.2 — Classification of Structures, Systems, and Components' },
      { id: '3.3', label: '3.3 — Wind and Tornado Loadings' },
      { id: '3.4', label: '3.4 — Water Level (Flood) Design' },
      { id: '3.5', label: '3.5 — Missile Protection' },
      { id: '3.6', label: '3.6 — Protection Against Dynamic Effects' },
      { id: '3.7', label: '3.7 — Seismic Design' },
      { id: '3.8', label: '3.8 — Design of Category I Structures' },
      { id: '3.9', label: '3.9 — Mechanical Systems and Components' },
      { id: '3.10', label: '3.10 — Seismic and Dynamic Qualification of Equipment' },
      { id: '3.11', label: '3.11 — Environmental Qualification of Equipment' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 4: Reactor',
    sections: [
      { id: '4.1', label: '4.1 — Summary Description' },
      { id: '4.2', label: '4.2 — Fuel System Design' },
      { id: '4.3', label: '4.3 — Nuclear Design' },
      { id: '4.4', label: '4.4 — Thermal and Hydraulic Design' },
      { id: '4.5', label: '4.5 — Reactor Materials' },
      { id: '4.6', label: '4.6 — Functional Design of Reactivity Control Systems' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 5: Reactor Coolant System',
    sections: [
      { id: '5.1', label: '5.1 — Summary Description' },
      { id: '5.2', label: '5.2 — Integrity of Reactor Coolant Pressure Boundary' },
      { id: '5.3', label: '5.3 — Reactor Vessel' },
      { id: '5.4', label: '5.4 — Component and Subsystem Design' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 6: Engineered Safety Features',
    sections: [
      { id: '6.1', label: '6.1 — ESF Materials' },
      { id: '6.2', label: '6.2 — Containment Systems' },
      { id: '6.3', label: '6.3 — Emergency Core Cooling System' },
      { id: '6.4', label: '6.4 — Habitability Systems' },
      { id: '6.5', label: '6.5 — ESF Filter Systems' },
      { id: '6.6', label: '6.6 — Inservice Inspection of Class 2 and 3 Components' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 7: Instrumentation & Controls',
    sections: [
      { id: '7.1', label: '7.1 — Fundamental Design Requirements' },
      { id: '7.2', label: '7.2 — Reactor Trip System' },
      { id: '7.3', label: '7.3 — Engineered Safety Features Actuation System' },
      { id: '7.4', label: '7.4 — Systems Required for Safe Shutdown' },
      { id: '7.5', label: '7.5 — Safety-Related Display Instrumentation' },
      { id: '7.6', label: '7.6 — Interlock Systems' },
      { id: '7.7', label: '7.7 — Control Systems' },
      { id: '7.8', label: '7.8 — Diverse Instrumentation and Control Systems' },
      { id: '7.9', label: '7.9 — Highly Integrated Control Rooms' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 8: Electric Power',
    sections: [
      { id: '8.1', label: '8.1 — Electric Power — Summary Description' },
      { id: '8.2', label: '8.2 — Offsite Power System' },
      { id: '8.3', label: '8.3 — Onsite Power Systems' },
      { id: '8.4', label: '8.4 — Station Blackout' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 9: Auxiliary Systems',
    sections: [
      { id: '9.1', label: '9.1 — Fuel Storage and Handling' },
      { id: '9.2', label: '9.2 — Water Systems' },
      { id: '9.3', label: '9.3 — Process Auxiliaries' },
      { id: '9.4', label: '9.4 — Air Conditioning, Heating, Cooling, and Ventilation' },
      { id: '9.5', label: '9.5 — Other Auxiliary Systems' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 10: Steam & Power Conversion',
    sections: [
      { id: '10.1', label: '10.1 — Summary Description' },
      { id: '10.2', label: '10.2 — Turbine-Generator' },
      { id: '10.3', label: '10.3 — Main Steam Supply System' },
      { id: '10.4', label: '10.4 — Other Features of Steam and Power Conversion' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 11–14: Radioactive Waste, Radiation, Operations, Testing',
    sections: [
      { id: '11.1', label: '11.1 — Source Terms' },
      { id: '11.2', label: '11.2 — Liquid Waste Management' },
      { id: '11.3', label: '11.3 — Gaseous Waste Management' },
      { id: '11.4', label: '11.4 — Solid Waste Management' },
      { id: '11.5', label: '11.5 — Process and Effluent Radiological Monitoring' },
      { id: '12.1', label: '12.1 — Radiation Sources' },
      { id: '12.2', label: '12.2 — Radiation Levels' },
      { id: '12.3', label: '12.3 — Radiation Protection Design Features' },
      { id: '12.4', label: '12.4 — Dose Assessment' },
      { id: '13.1', label: '13.1 — Management and Technical Support' },
      { id: '13.2', label: '13.2 — Training' },
      { id: '13.5', label: '13.5 — Emergency Planning' },
      { id: '14.2', label: '14.2 — Initial Plant Test Program' },
      { id: '14.3', label: '14.3 — ITAAC' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 15: Accident Analysis',
    sections: [
      { id: '15.0', label: '15.0 — Accident Analysis — General' },
      { id: '15.1', label: '15.1 — Increase in Heat Removal' },
      { id: '15.2', label: '15.2 — Decrease in Heat Removal' },
      { id: '15.3', label: '15.3 — Decrease in Reactor Coolant System Flow Rate' },
      { id: '15.4', label: '15.4 — Reactivity and Power Distribution Anomalies' },
      { id: '15.5', label: '15.5 — Increase in Reactor Coolant Inventory' },
      { id: '15.6', label: '15.6 — Decrease in Reactor Coolant Inventory' },
      { id: '15.7', label: '15.7 — Radioactive Release from a Subsystem or Component' },
    ],
  },
  {
    title: 'NUREG-0800 — Ch. 16–19: Tech Specs, QA, HFE, Severe Accidents',
    sections: [
      { id: '16.0', label: '16.0 — Technical Specifications' },
      { id: '17.1', label: '17.1 — Quality Assurance During Design and Construction' },
      { id: '17.2', label: '17.2 — QA During Operations' },
      { id: '18.0', label: '18.0 — Human Factors Engineering' },
      { id: '19.0', label: '19.0 — Severe Accident Considerations' },
      { id: '19.1', label: '19.1 — Identification and Analysis of Severe Accidents' },
      { id: '19.2', label: '19.2 — Severe Accident Mitigation' },
    ],
  },
  {
    title: '10 CFR — Federal Regulations',
    sections: [
      { id: '20', label: '10 CFR 20 — Standards for Radiation Protection' },
      { id: '50', label: '10 CFR 50 — Domestic Licensing of Production and Utilization Facilities' },
      { id: '50.46', label: '10 CFR 50.46 — ECCS Acceptance Criteria' },
      { id: '50.59', label: '10 CFR 50.59 — Changes, Tests, and Experiments' },
      { id: '50.61', label: '10 CFR 50.61 — Fracture Toughness (PTS)' },
      { id: '51', label: '10 CFR 51 — Environmental Protection' },
      { id: '52', label: '10 CFR 52 — Licenses, Certifications, and Approvals' },
      { id: '72', label: '10 CFR 72 — Spent Fuel Storage' },
      { id: '73', label: '10 CFR 73 — Physical Protection' },
      { id: '100', label: '10 CFR 100 — Reactor Site Criteria' },
    ],
  },
  {
    title: 'Regulatory Guides — Division 1 (Safety)',
    sections: [
      { id: 'RG-1.3', label: 'RG 1.3 — Assumptions for Evaluating LOCA Fission Product Release' },
      { id: 'RG-1.4', label: 'RG 1.4 — Assumptions for Evaluating Habitability of Control Room' },
      { id: 'RG-1.17', label: 'RG 1.17 — QA During Construction' },
      { id: 'RG-1.18', label: 'RG 1.18 — Structural Acceptance Test for Concrete Containment' },
      { id: 'RG-1.19', label: 'RG 1.19 — NDE of Primary Containment Liner Welds' },
      { id: 'RG-1.26', label: 'RG 1.26 — Quality Group Classifications' },
      { id: 'RG-1.29', label: 'RG 1.29 — Seismic Design Classification' },
      { id: 'RG-1.47', label: 'RG 1.47 — Bypassed and Inoperable Status Indication' },
      { id: 'RG-1.52', label: 'RG 1.52 — Design, Testing, and Maintenance of ESF Atmosphere Cleanup Systems' },
      { id: 'RG-1.59', label: 'RG 1.59 — Design Basis Floods for Nuclear Power Plants' },
      { id: 'RG-1.60', label: 'RG 1.60 — Design Response Spectra for Seismic Design' },
      { id: 'RG-1.61', label: 'RG 1.61 — Damping Values for Seismic Design' },
      { id: 'RG-1.92', label: 'RG 1.92 — Combining Modal Responses and Spatial Components' },
      { id: 'RG-1.97', label: 'RG 1.97 — Accident Monitoring Instrumentation' },
      { id: 'RG-1.99', label: 'RG 1.99 — Radiation Embrittlement of Reactor Vessel Materials' },
      { id: 'RG-1.105', label: 'RG 1.105 — Setpoints for Safety-Related Instrumentation' },
      { id: 'RG-1.147', label: 'RG 1.147 — Inservice Inspection Code Cases' },
      { id: 'RG-1.161', label: 'RG 1.161 — Reactor Pressure Vessel Upper-Shelf Energy' },
      { id: 'RG-1.183', label: 'RG 1.183 — Alternative Source Terms' },
      { id: 'RG-1.200', label: 'RG 1.200 — Probabilistic Risk Assessment' },
      { id: 'RG-1.206', label: 'RG 1.206 — Combined License Applications' },
    ],
  },
  {
    title: 'Regulatory Guides — Division 4 (Environmental)',
    sections: [
      { id: 'RG-4.2', label: 'RG 4.2 — Preparation of Environmental Reports' },
      { id: 'RG-4.7', label: 'RG 4.7 — General Site Suitability' },
      { id: 'RG-4.11', label: 'RG 4.11 — Terrestrial Environmental Studies' },
      { id: 'RG-4.13', label: 'RG 4.13 — Aquatic Environmental Studies' },
    ],
  },
]

interface Props {
  value: string[]
  onChange: (sections: string[]) => void
}

export function SRPSectionPicker({ value, onChange }: Props) {
  const [custom, setCustom] = useState('')
  const [openGroups, setOpenGroups] = useState<Set<string>>(new Set())

  const toggle = (id: string) => {
    onChange(value.includes(id) ? value.filter(s => s !== id) : [...value, id])
  }

  const toggleGroup = (title: string) => {
    setOpenGroups(prev => {
      const next = new Set(prev)
      next.has(title) ? next.delete(title) : next.add(title)
      return next
    })
  }

  const selectAll = (group: Group, e: React.MouseEvent) => {
    e.stopPropagation()
    const ids = group.sections.map(s => s.id)
    const allSelected = ids.every(id => value.includes(id))
    if (allSelected) {
      onChange(value.filter(id => !ids.includes(id)))
    } else {
      onChange([...value.filter(id => !ids.includes(id)), ...ids])
    }
  }

  const addCustom = () => {
    const id = custom.trim()
    if (id && !value.includes(id)) onChange([...value, id])
    setCustom('')
  }

  return (
    <div className="space-y-2">
      {/* Group accordions */}
      <div className="border rounded-lg divide-y text-sm">
        {GROUPS.map(group => {
          const isOpen = openGroups.has(group.title)
          const selectedInGroup = group.sections.filter(s => value.includes(s.id)).length
          const allSelected = group.sections.every(s => value.includes(s.id))
          return (
            <div key={group.title}>
              <button
                type="button"
                onClick={() => toggleGroup(group.title)}
                className="w-full flex items-center justify-between px-3 py-2 text-left hover:bg-gray-50 transition-colors"
              >
                <span className="font-medium text-gray-700">{group.title}</span>
                <div className="flex items-center gap-2 shrink-0">
                  {selectedInGroup > 0 && (
                    <span className="text-xs bg-blue-100 text-blue-700 px-1.5 py-0.5 rounded-full font-medium">
                      {selectedInGroup}
                    </span>
                  )}
                  <span
                    onClick={e => selectAll(group, e)}
                    className="text-xs text-blue-600 hover:text-blue-800 hover:underline px-1"
                  >
                    {allSelected ? 'deselect all' : 'select all'}
                  </span>
                  <span className="text-gray-400">{isOpen ? '▴' : '▾'}</span>
                </div>
              </button>
              {isOpen && (
                <div className="px-3 pb-3 pt-1 flex flex-wrap gap-2">
                  {group.sections.map(s => (
                    <button
                      key={s.id}
                      type="button"
                      onClick={() => toggle(s.id)}
                      className={cn(
                        'px-2.5 py-1 rounded-full text-xs border transition-colors',
                        value.includes(s.id)
                          ? 'bg-blue-600 text-white border-blue-600'
                          : 'bg-white text-gray-700 border-gray-300 hover:border-blue-400',
                      )}
                    >
                      {s.label}
                    </button>
                  ))}
                </div>
              )}
            </div>
          )
        })}
      </div>

      {/* Custom entry */}
      <div className="flex gap-2">
        <input
          type="text"
          value={custom}
          onChange={e => setCustom(e.target.value)}
          onKeyDown={e => e.key === 'Enter' && (e.preventDefault(), addCustom())}
          placeholder="Add any section or topic (e.g. 10.4, 50.46, RG-1.26)"
          className="flex-1 text-sm border rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-blue-400"
        />
        <button
          type="button"
          onClick={addCustom}
          className="px-3 py-1 text-sm bg-gray-100 border rounded hover:bg-gray-200"
        >
          Add
        </button>
      </div>

      {value.length > 0 && (
        <p className="text-xs text-gray-500">Selected: {value.join(', ')}</p>
      )}
    </div>
  )
}
