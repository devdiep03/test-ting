"use client"

import React, {useEffect, useRef, useState} from 'react';

// * Import CSS file, you can use CSS module if you want
// ! Change your CSS inside this file
import './page.css'

interface Kols {
	KolID: number;
	UserProfileID: number;
	Language: string;
	Education: string;
	ExpectedSalary: number;
	ExpectedSalaryEnable: boolean;
	ChannelSettingTypeID: number;
	IDFrontURL: string;
	IDBackURL: string;
	PortraitURL: string;
	RewardID: number;
	PaymentMethodID: number;
	TestimonialsID: number;
	VerificationStatus: string;
	Enabled: boolean;
	ActiveDate: string;
	Active: boolean;
	CreatedBy: string;
	CreatedDate: string;
	ModifiedBy: string;
	ModifiedDate: string;
	IsRemove: boolean;
	IsOnBoarding: boolean;
	Code: string;
	PortraitRightURL: string;
	PortraitLeftURL: string;
	LivenessStatus: string;
}

interface ApiResponse {
	result: string;
	errorMessage: string;
	pageIndex: number;
	pageSize: number;
	totalCount: number;
	KolInformation: Kols[];
}

const Page = () => {
    // * Use useState to store Kols from API 
    // ! (if you have more optimized way to store data, PLEASE FEELS FREE TO CHANGE)
	const [Kols, setKols] = useState<Kols[]>([]);
	const [loading, setLoading] = useState(true);
	const [error, setError] = useState<string | null>(null);
	const scrollContainerRef = useRef<HTMLDivElement>(null);

    // * Fetch API over here 
    // * Use useEffect to fetch data from API 
    useEffect(() => {
		const fetchKols = async () => {
			try {
				setLoading(true);
				const response = await fetch('http://localhost:8081/kols?pageIndex=1&pageSize=100');
				
				if (!response.ok) {
					throw new Error('Failed to fetch KOLs');
				}

				const data: ApiResponse = await response.json();
				
				if (data.result === 'Success') {
					setKols(data.KolInformation);
				} else {
					setError(data.errorMessage || 'Unknown error occurred');
				}
			} catch (err) {
				setError(err instanceof Error ? err.message : 'Failed to fetch data');
			} finally {
				setLoading(false);
			}
		};

		fetchKols();
    }, []);

	const scrollLeft = () => {
		if (scrollContainerRef.current) {
			scrollContainerRef.current.scrollBy({
				left: -300,
				behavior: 'smooth'
			});
		}
	};

	const scrollRight = () => {
		if (scrollContainerRef.current) {
			scrollContainerRef.current.scrollBy({
				left: 300,
				behavior: 'smooth'
			});
		}
	};

    return (
        <>
            <div className="container">
				<h1 className='header'>KOL Information Dashboard</h1>
				
				{loading && <div className="loading">Loading KOLs...</div>}
				
				{error && <div className="error">Error: {error}</div>}
				
				{!loading && !error && (
					<div className="kol-section">
						<button className="scroll-btn scroll-left" onClick={scrollLeft}>
							<span>←</span>
						</button>
						
						<div className="kol-list-container" ref={scrollContainerRef}>
							{Kols.map((kol) => (
								<div key={kol.KolID} className="kol-card">
									<div className="kol-header">
										<img 
											src={kol.PortraitURL || 'https://via.placeholder.com/100'} 
											alt={kol.Code}
											className="kol-portrait"
										/>
										<div className="kol-title">
											<h3>{kol.Code}</h3>
											<span className={`status-badge ${kol.VerificationStatus.toLowerCase()}`}>
												{kol.VerificationStatus}
											</span>
										</div>
									</div>
									
									<div className="kol-details">
										<div className="detail-row">
											<span className="label">KOL ID:</span>
											<span className="value">{kol.KolID}</span>
										</div>
										<div className="detail-row">
											<span className="label">Language:</span>
											<span className="value">{kol.Language.toUpperCase()}</span>
										</div>
										<div className="detail-row">
											<span className="label">Education:</span>
											<span className="value">{kol.Education}</span>
										</div>
										<div className="detail-row">
											<span className="label">Expected Salary:</span>
											<span className="value">
												{kol.ExpectedSalaryEnable ? `$${kol.ExpectedSalary.toLocaleString()}` : 'N/A'}
											</span>
										</div>
										<div className="detail-row">
											<span className="label">Liveness:</span>
											<span className={`status ${kol.LivenessStatus.toLowerCase()}`}>
												{kol.LivenessStatus}
											</span>
										</div>
										<div className="detail-row">
											<span className="label">Status:</span>
											<span className={`status ${kol.Active ? 'active' : 'inactive'}`}>
												{kol.Active ? 'Active' : 'Inactive'}
											</span>
										</div>
										<div className="detail-row">
											<span className="label">Onboarding:</span>
											<span className="value">{kol.IsOnBoarding ? 'Yes' : 'No'}</span>
										</div>
									</div>
								</div>
							))}
						</div>
						
						<button className="scroll-btn scroll-right" onClick={scrollRight}>
							<span>→</span>
						</button>
					</div>
				)}
				
				{!loading && !error && (
					<div className="total-count">
						Total KOLs: {Kols.length}
					</div>
				)}
			</div>
        </>
    )
};

export default Page;