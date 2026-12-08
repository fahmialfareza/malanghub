import { connect } from "react-redux";
import { useRouter } from "next/router";
import { RootState } from "../../redux/store"; // Assuming you have RootState from your redux store
import { ComponentType, FC } from "react";
import { UserProfile } from "../../models/user";

interface PrivateRouteProps {
  component: ComponentType;
  user: {
    isAuthenticated: boolean;
    user: UserProfile | null;
  };
}

const PrivateRoute: FC<PrivateRouteProps> = ({
  component: Component,
  user: { isAuthenticated, user },
}) => {
  const router = useRouter();

  // If the user is not authenticated, redirect to sign in page
  if (!isAuthenticated && !user) {
    if (!router.isReady) return null;

    router.push("/signin");
    return null; // Don't return anything while redirecting
  }

  // If the user is authenticated, render the component
  return <Component />;
};

const mapStateToProps = (state: RootState) => ({
  user: state.user,
});

export default connect(mapStateToProps)(PrivateRoute);
